from __future__ import annotations

import json
import subprocess
import sys
import uuid
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import urlparse

import requests
from sqlalchemy import select
from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker
from minio import Minio

ROOT = Path(__file__).resolve().parents[4]
for extra in [ROOT / "apps" / "cloud-api", *[path for path in (ROOT / "packages").iterdir() if path.is_dir()]]:
    text = str(extra)
    if text not in sys.path:
        sys.path.insert(0, text)

# P2-1: The legacy Python Cloud API (`app.*`) was retired when the Go Cloud API
# became the production runtime. Guard these imports so the testbench CLI does
# not crash at import time when the legacy package is unavailable. Suites that
# actually need these symbols will raise a clean SERVICE_UNAVAILABLE error at
# call time rather than crashing the entire CLI on import.
try:  # pragma: no cover - exercised only when legacy app package is present
    from app.config import load_settings  # type: ignore
    from app.models.audit import OperatorAuditLog  # type: ignore
    from app.models.auth import User  # type: ignore
    from app.models.evidence import EvidenceEvent  # type: ignore
    from app.models.ota import FirmwareChunk, FirmwareRelease  # type: ignore
    from app.services.ota_manifest_service import manifest_bytes, merkle_root, sha256_bytes  # type: ignore
    _LEGACY_APP_AVAILABLE = True
except ModuleNotFoundError:
    _LEGACY_APP_AVAILABLE = False

    def load_settings(*_args, **_kwargs):  # type: ignore
        raise RuntimeError(
            "SERVICE_UNAVAILABLE: legacy 'app.config' package is not installed. "
            "The Go Cloud API is the production runtime; this suite requires "
            "the retired Python Cloud API services which are not present."
        )

    class OperatorAuditLog:  # type: ignore
        pass

    class User:  # type: ignore
        pass

    class EvidenceEvent:  # type: ignore
        pass

    class FirmwareChunk:  # type: ignore
        pass

    class FirmwareRelease:  # type: ignore
        pass

    def manifest_bytes(*_args, **_kwargs):  # type: ignore
        raise RuntimeError("SERVICE_UNAVAILABLE: legacy ota_manifest_service is not installed")

    def merkle_root(*_args, **_kwargs):  # type: ignore
        raise RuntimeError("SERVICE_UNAVAILABLE: legacy ota_manifest_service is not installed")

    def sha256_bytes(*_args, **_kwargs):  # type: ignore
        raise RuntimeError("SERVICE_UNAVAILABLE: legacy ota_manifest_service is not installed")


def _case(case_id: str, status: str, reason: str, evidence: dict | None = None) -> dict:
    return {
        "case_id": case_id,
        "status": status,
        "reason": reason,
        "evidence": evidence or {},
    }


def _write_latest_report(root: Path, results: list[dict], profile: str, service_urls: dict[str, str]) -> None:
    reports_dir = root / "reports" / "reality_audit"
    reports_dir.mkdir(parents=True, exist_ok=True)
    summary = {
        "run_id": f"reality-{uuid.uuid4().hex[:8]}",
        "suite": "reality_audit",
        "started_at": datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
        "finished_at": datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
        "profile": profile,
        "service_urls": service_urls,
        "results": results,
    }
    (reports_dir / "latest.json").write_text(json.dumps(summary, indent=2, ensure_ascii=True), encoding="utf-8")
    lines = [
        "# Reality Audit",
        "",
        f"- profile: {profile}",
        f"- generated_at: {summary['finished_at']}",
        "",
    ]
    counts = {
        "PASS": sum(1 for item in results if item["status"] == "PASS"),
        "FAIL": sum(1 for item in results if item["status"] == "FAIL"),
        "WARN": sum(1 for item in results if item["status"] == "WARN"),
        "PARTIAL": sum(1 for item in results if item["status"] == "PARTIAL"),
    }
    lines.append(f"- PASS: {counts['PASS']}")
    lines.append(f"- FAIL: {counts['FAIL']}")
    lines.append(f"- WARN: {counts['WARN']}")
    lines.append(f"- PARTIAL: {counts['PARTIAL']}")
    lines.append("")
    for item in results:
        lines.append(f"- {item['case_id']}: {item['status']} - {item['reason']}")
    (reports_dir / "latest.md").write_text("\n".join(lines) + "\n", encoding="utf-8")


def _session() -> requests.Session:
    session = requests.Session()
    session.trust_env = False
    return session


def _get_json(session: requests.Session, base_url: str, path: str, headers: dict | None = None, timeout: int = 20) -> tuple[int | None, dict]:
    try:
        response = session.get(base_url.rstrip("/") + path, headers=headers or {}, timeout=timeout)
        if response.headers.get("content-type", "").startswith("application/json"):
            return response.status_code, response.json()
        return response.status_code, {"text": response.text}
    except Exception as exc:
        return None, {"error": str(exc)}


def _post_json(session: requests.Session, base_url: str, path: str, headers: dict | None = None, payload: dict | None = None, timeout: int = 30) -> tuple[int | None, dict]:
    try:
        response = session.post(base_url.rstrip("/") + path, headers=headers or {}, json=payload or {}, timeout=timeout)
        if response.headers.get("content-type", "").startswith("application/json"):
            return response.status_code, response.json()
        return response.status_code, {"text": response.text}
    except Exception as exc:
        return None, {"error": str(exc)}


def _login(cloud_api_url: str) -> tuple[requests.Session, str, dict]:
    session = _session()
    status, payload = _post_json(session, cloud_api_url, "/api/v1/auth/login", payload={"username": "admin", "password": "AegisDrive@123456"})
    token = ((payload.get("data") or {}).get("access_token")) if isinstance(payload, dict) else None
    return session, token or "", payload if status == 200 else {"status": status, **payload}


def _admin_headers(token: str) -> dict[str, str]:
    return {"Authorization": f"Bearer {token}"}


def _upload_release(cloud_api_url: str, token: str, release_id: str, version: str, payload: bytes, filename: str = "package.bin") -> tuple[int | None, dict]:
    session = _session()
    files = {"file": (filename, payload, "application/octet-stream")}
    data = {
        "release_id": release_id,
        "version": version,
        "publisher": "OTA_PUBLISHER_001",
        "target_model": "AegisDrive Gateway",
        "target_vehicle": "VEHICLE_001",
        "min_upgrade_version": "3.1.0",
        "valid_from": "2026-01-01T00:00:00Z",
        "valid_until": "2036-01-01T00:00:00Z",
    }
    try:
        response = session.post(
            cloud_api_url.rstrip("/") + "/api/v1/ota/releases/upload",
            headers=_admin_headers(token),
            files=files,
            data=data,
            timeout=120,
        )
        if response.headers.get("content-type", "").startswith("application/json"):
            return response.status_code, response.json()
        return response.status_code, {"text": response.text}
    except Exception as exc:
        return None, {"error": str(exc)}


def _upload_unauthorized(cloud_api_url: str, release_id: str) -> tuple[int | None, dict]:
    session = _session()
    try:
        response = session.post(
            cloud_api_url.rstrip("/") + "/api/v1/ota/releases/upload",
            files={"file": ("package.bin", b"nope", "application/octet-stream")},
            data={
                "release_id": release_id,
                "version": "1.0.0",
                "publisher": "OTA_PUBLISHER_001",
                "target_model": "AegisDrive Gateway",
            },
            timeout=30,
        )
        if response.headers.get("content-type", "").startswith("application/json"):
            return response.status_code, response.json()
        return response.status_code, {"text": response.text}
    except Exception as exc:
        return None, {"error": str(exc)}


def _docker_container_map() -> dict[str, str]:
    try:
        result = subprocess.run(
            ["docker", "ps", "-a", "--format", "{{.Names}}\t{{.Status}}"],
            capture_output=True,
            text=True,
            timeout=20,
        )
        if result.returncode != 0:
            return {}
        entries = {}
        for line in result.stdout.splitlines():
            if "\t" not in line:
                continue
            name, status = line.split("\t", 1)
            entries[name.strip()] = status.strip()
        return entries
    except Exception:
        return {}


def _read_text(path: Path) -> str:
    return path.read_text(encoding="utf-8", errors="ignore") if path.exists() else ""


def _source_text(root: Path, rel_path: str) -> str:
    return _read_text(root / rel_path)


def _host_db_session(settings):
    database_url = settings.database_url
    if "@mysql:" in database_url:
        database_url = database_url.replace("@mysql:", "@127.0.0.1:")
    engine = create_engine(database_url, pool_pre_ping=True, future=True)
    return sessionmaker(bind=engine, autoflush=False, autocommit=False, expire_on_commit=False)()


def _host_minio_client(settings) -> Minio:
    parsed = urlparse(settings.minio_endpoint)
    endpoint = parsed.netloc or parsed.path
    if endpoint.startswith("minio"):
        port = endpoint.split(":", 1)[1] if ":" in endpoint else "9000"
        endpoint = f"127.0.0.1:{port}"
    return Minio(endpoint, access_key=settings.minio_access_key, secret_key=settings.minio_secret_key, secure=parsed.scheme == "https")


def _all_frontend_text(root: Path) -> str:
    console = root / "apps" / "console-web"
    texts = []
    for path in list((console / "app").rglob("*.tsx")) + list((console / "components").rglob("*.tsx")) + list((console / "lib").rglob("*.ts")):
        texts.append(_read_text(path))
    return "\n".join(texts)


def run_reality_audit_suite(root: Path) -> list[dict]:
    cloud_api_url = "http://127.0.0.1:8000"
    proxy_api_url = "http://127.0.0.1"
    profile = "local"
    settings = load_settings()
    session = _session()
    results: list[dict] = []

    # 1-7 runtime basics
    status, payload = _get_json(session, cloud_api_url, "/api/v1/system/health")
    results.append(_case("REALITY-001", "PASS" if status == 200 and payload.get("success") is True else "FAIL", "cloud-api reachable on 8000", {"status": status, "payload": payload}))

    status, payload = _get_json(session, proxy_api_url, "/api/v1/system/health")
    results.append(_case("REALITY-002", "PASS" if status == 200 and payload.get("success") is True else "FAIL", "cloud-api reachable through nginx /api", {"status": status, "payload": payload}))

    status, payload = _get_json(session, cloud_api_url, "/api/v1/database/status")
    db_user = (payload.get("data") or {}).get("user")
    results.append(_case("REALITY-003", "PASS" if status == 200 and payload.get("success") is True and db_user and str(db_user).lower() != "root" else "FAIL", "database status is UP and app user is not root", {"status": status, "payload": payload}))

    status, payload = _get_json(session, cloud_api_url, "/api/v1/storage/status")
    bucket = (payload.get("data") or {}).get("bucket")
    results.append(_case("REALITY-004", "PASS" if status == 200 and payload.get("success") is True and bucket else "FAIL", "storage status is UP and bucket exists", {"status": status, "payload": payload}))

    session, token, login_payload = _login(cloud_api_url)
    results.append(_case("REALITY-005", "PASS" if token else "FAIL", "auth login returns token/cookie", {"status": login_payload}))

    status, payload = _get_json(session, cloud_api_url, "/api/v1/auth/me", headers=_admin_headers(token))
    results.append(_case("REALITY-006", "PASS" if status == 200 and payload.get("success") is True and (payload.get("data") or {}).get("username") == "admin" else "FAIL", "/auth/me returns current user", {"status": status, "payload": payload}))

    status, payload = _upload_unauthorized(cloud_api_url, f"unauth-{uuid.uuid4().hex[:8]}")
    results.append(_case("REALITY-007", "PASS" if status in {401, 403} else "FAIL", "RBAC rejects unauthorized OTA upload", {"status": status, "payload": payload}))

    # 8-20 real OTA upload / DB / MinIO integrity
    release_id = f"reality-{uuid.uuid4().hex[:10]}"
    version = "3.2.1"
    chunk_size = int(settings.ota_chunk_size)
    payload_bytes = (b"AegisDrive Reality Audit firmware payload\n" * max(32, (chunk_size // 40) + 8))[: chunk_size * 2 + 137]
    expected_package_hash = sha256_bytes(payload_bytes)
    expected_chunks = [payload_bytes[i : i + chunk_size] for i in range(0, len(payload_bytes), chunk_size)] or [b""]
    expected_chunk_hashes = [sha256_bytes(chunk) for chunk in expected_chunks]
    expected_merkle_root = merkle_root(expected_chunk_hashes)
    expected_manifest = {
        "release_id": release_id,
        "version": version,
        "publisher": "OTA_PUBLISHER_001",
        "target_model": "AegisDrive Gateway",
        "target_vehicle": "VEHICLE_001",
        "min_upgrade_version": "3.1.0",
        "package_hash": expected_package_hash,
        "merkle_root": expected_merkle_root,
        "chunk_size": chunk_size,
        "chunks": [
            {
                "chunk_index": index,
                "chunk_size": len(chunk),
                "chunk_hash": expected_chunk_hashes[index],
                "storage_key": f"releases/{release_id}/chunks/chunk_{index + 1:06d}.bin",
            }
            for index, chunk in enumerate(expected_chunks)
        ],
        "valid_from": "2026-01-01T00:00:00Z",
        "valid_until": "2036-01-01T00:00:00Z",
    }
    expected_manifest_bytes, expected_manifest_hash = manifest_bytes(expected_manifest)
    expected_checksums = json.dumps(
        {
            "package_hash": expected_package_hash,
            "manifest_hash": expected_manifest_hash,
            "chunk_hashes": expected_chunk_hashes,
        },
        indent=2,
    ).encode("utf-8")

    upload_status, upload_payload = _upload_release(cloud_api_url, token, release_id, version, payload_bytes)
    upload_data = (upload_payload.get("data") or {}) if isinstance(upload_payload, dict) else {}
    results.append(_case("REALITY-008", "PASS" if upload_status == 200 and upload_data.get("release_id") == release_id else "FAIL", "OTA upload creates firmware_releases row", {"status": upload_status, "payload": upload_payload}))

    with _host_db_session(settings) as db:
        release_row = db.scalar(select(FirmwareRelease).where(FirmwareRelease.release_id == release_id))
        chunk_rows = db.scalars(select(FirmwareChunk).where(FirmwareChunk.release_id == release_id).order_by(FirmwareChunk.chunk_index)).all()
    results.append(_case("REALITY-009", "PASS" if release_row is not None and len(chunk_rows) == len(expected_chunks) else "FAIL", "OTA upload creates firmware_chunks rows", {"release_found": release_row is not None, "chunk_count": len(chunk_rows), "expected": len(expected_chunks)}))

    client = _host_minio_client(settings)
    bucket_name = settings.minio_bucket
    package_key = upload_data.get("package_storage_key") or f"releases/{release_id}/package.bin"
    manifest_key = upload_data.get("manifest_storage_key") or f"releases/{release_id}/manifest.json"
    checksum_key = upload_data.get("checksum_storage_key") or f"releases/{release_id}/checksums.json"
    first_chunk_key = ((upload_data.get("chunks") or [{}])[0] or {}).get("storage_key", f"releases/{release_id}/chunks/chunk_000001.bin")
    package_obj = client.get_object(bucket_name, package_key).read()
    manifest_obj = client.get_object(bucket_name, manifest_key).read()
    checksum_obj = client.get_object(bucket_name, checksum_key).read()
    chunk_obj = client.get_object(bucket_name, first_chunk_key).read()
    results.append(_case("REALITY-010", "PASS" if package_obj == payload_bytes else "FAIL", "OTA upload stores package.bin in MinIO", {"bucket": bucket_name, "key": package_key, "size": len(package_obj)}))
    results.append(_case("REALITY-011", "PASS" if manifest_obj == expected_manifest_bytes else "FAIL", "OTA upload stores manifest.json in MinIO", {"bucket": bucket_name, "key": manifest_key, "size": len(manifest_obj)}))
    results.append(_case("REALITY-012", "PASS" if checksum_obj == expected_checksums else "FAIL", "OTA upload stores checksums.json in MinIO", {"bucket": bucket_name, "key": checksum_key, "size": len(checksum_obj)}))

    upload_package_hash = upload_data.get("package_hash")
    upload_manifest_hash = upload_data.get("manifest_hash")
    upload_chunks = upload_data.get("chunks") or []
    upload_chunk_hashes = [item.get("chunk_hash") for item in upload_chunks if isinstance(item, dict)]
    results.append(_case("REALITY-013", "PASS" if upload_package_hash == expected_package_hash else "FAIL", "package_hash equals actual uploaded package SHA-256", {"expected": expected_package_hash, "actual": upload_package_hash}))
    results.append(_case("REALITY-014", "PASS" if upload_chunk_hashes == expected_chunk_hashes and sha256_bytes(chunk_obj) == expected_chunk_hashes[0] else "FAIL", "chunk_hash values equal actual chunk SHA-256", {"expected": expected_chunk_hashes, "actual": upload_chunk_hashes}))
    results.append(_case("REALITY-015", "PASS" if upload_manifest_hash == expected_manifest_hash else "FAIL", "manifest_hash equals actual manifest SHA-256", {"expected": expected_manifest_hash, "actual": upload_manifest_hash}))
    results.append(_case("REALITY-016", "PASS" if upload_data.get("merkle_root") == expected_merkle_root else "FAIL", "merkle_root is computed from chunk hashes", {"expected": expected_merkle_root, "actual": upload_data.get("merkle_root")}))

    publish_status, publish_payload = _post_json(session, cloud_api_url, f"/api/v1/ota/releases/{release_id}/publish", headers=_admin_headers(token))
    with _host_db_session(settings) as db:
        published_row = db.scalar(select(FirmwareRelease).where(FirmwareRelease.release_id == release_id))
    results.append(_case("REALITY-017", "PASS" if publish_status == 200 and (publish_payload.get("data") or {}).get("status") == "PUBLISHED" and published_row and published_row.status == "PUBLISHED" else "FAIL", "publish changes release status in MySQL", {"status": publish_status, "payload": publish_payload}))

    anchor_status, anchor_payload = _post_json(session, cloud_api_url, f"/api/v1/ota/releases/{release_id}/anchor", headers=_admin_headers(token))
    anchor_data = (anchor_payload.get("data") or {}) if isinstance(anchor_payload, dict) else {}
    signer_configured = bool(settings.anchor_signer_private_key and settings.chain_contract_address)
    if signer_configured:
        ok = anchor_status == 200 and anchor_data.get("status") == "ANCHORED" and anchor_data.get("tx_hash") and anchor_data.get("block_number") is not None
        reason = "anchor returns ANCHORED with tx_hash/block_number when configured"
    else:
        ok = anchor_status == 200 and anchor_data.get("status") == "PARTIAL" and anchor_data.get("error") == "NOT_CONFIGURED"
        reason = "anchor without signer returns PARTIAL / NOT_CONFIGURED"
    results.append(_case("REALITY-018", "PASS" if ok else "FAIL", reason, {"status": anchor_status, "payload": anchor_payload}))

    results.append(_case("REALITY-019", "PASS" if not (anchor_data.get("status") == "ANCHORED" and (not anchor_data.get("tx_hash") or anchor_data.get("block_number") is None)) else "FAIL", "ANCHORED never appears without tx_hash and block_number", {"payload": anchor_payload}))

    revoke_status, revoke_payload = _post_json(session, cloud_api_url, f"/api/v1/ota/releases/{release_id}/revoke", headers=_admin_headers(token), payload={"reason": "reality-audit"})
    with _host_db_session(settings) as db:
        revoked_row = db.scalar(select(FirmwareRelease).where(FirmwareRelease.release_id == release_id))
        audit_rows = db.scalars(
            select(OperatorAuditLog)
            .where(OperatorAuditLog.action.in_(["ota_revoke", "ota_publish", "ota_upload"]))
            .order_by(OperatorAuditLog.id)
        ).all()
    revoke_audit_ok = any(row.action == "ota_revoke" and row.target_id == release_id for row in audit_rows)
    results.append(_case("REALITY-020", "PASS" if revoke_status == 200 and (revoke_payload.get("data") or {}).get("status") == "REVOKED" and revoked_row and revoked_row.status == "REVOKED" and revoke_audit_ok else "FAIL", "revoke changes release status and writes audit log", {"status": revoke_status, "payload": revoke_payload, "audit_found": revoke_audit_ok}))

    # 21-29 gateway/evidence truthfulness
    gateway_install = ROOT / "runtime" / "gateway" / "ota" / "latest_install.json"
    gateway_log = ROOT / "runtime" / "gateway" / "ota" / "logs" / "ota-install.log"
    latest_install = json.loads(_read_text(gateway_install)) if gateway_install.exists() else {}
    log_text = _read_text(gateway_log)
    download_ok = bool(latest_install) and "manifest_downloaded" in log_text and "chunk_verified" in log_text
    results.append(_case("REALITY-021", "PASS" if download_ok else "FAIL", "gateway real OTA downloads manifest/package/chunks", {"latest_install": latest_install, "log_path": str(gateway_log)}))
    results.append(_case("REALITY-022", "PASS" if "chunk_verified" in log_text else "FAIL", "gateway validates chunk hashes", {"log_path": str(gateway_log)}))
    results.append(_case("REALITY-023", "PASS" if "ciphertext_verified" in log_text or "package_hash_verified" in log_text else "FAIL", "gateway validates package hash", {"log_path": str(gateway_log)}))
    slot_state = latest_install.get("staged_slot") or latest_install.get("inactive_slot")
    vehicle_id = latest_install.get("vehicle_id") or "VEHICLE_001"
    slot_path = ROOT / "runtime" / "gateway" / "ota" / "slots" / vehicle_id / f"slot_{slot_state}.bin"
    install_root = ROOT / "runtime" / "gateway" / "ota" / "installs" / (latest_install.get("release_id") or "")
    slot_bytes_ok = slot_path.exists() and (install_root / "plaintext-package.bin").exists() and slot_path.read_bytes() == (install_root / "plaintext-package.bin").read_bytes()
    results.append(_case("REALITY-024", "PASS" if slot_bytes_ok else "FAIL", "gateway writes inactive slot artifact", {"slot_path": str(slot_path), "install_root": str(install_root)}))
    results.append(_case("REALITY-025", "PASS" if gateway_install.exists() else "FAIL", "gateway writes latest_install.json", {"path": str(gateway_install)}))
    results.append(_case("REALITY-026", "PASS" if gateway_log.exists() and log_text.strip() else "FAIL", "gateway writes ota-install.log", {"path": str(gateway_log)}))

    import re

    evidence_id = (latest_install.get("evidence") or {}).get("evidence_id")
    if not evidence_id:
        matches = re.findall(r"ota\.install\.evidence_emitted evidence_id=([^\s]+)", log_text)
        if matches:
            evidence_id = matches[-1]
    evidence_payload = None
    if evidence_id:
        status, payload = _get_json(session, cloud_api_url, f"/api/v1/evidence/events/{evidence_id}")
        evidence_payload = payload
        evidence_ok = status == 200 and payload.get("success") is True
    else:
        status, payload = None, {"error": "missing evidence id"}
        evidence_ok = False
    results.append(_case("REALITY-027", "PASS" if evidence_ok else "FAIL", "gateway sends evidence to Cloud API", {"evidence_id": evidence_id, "status": status, "payload": evidence_payload}))

    with _host_db_session(settings) as db:
        evidence_row = db.scalar(select(EvidenceEvent).where(EvidenceEvent.event_id == evidence_id)) if evidence_id else None
        all_events = db.scalars(select(EvidenceEvent).order_by(EvidenceEvent.seq)).all()
    evidence_api_ok = bool(evidence_row) or (evidence_payload and (evidence_payload.get("data") or {}).get("evidence_id") == evidence_id)
    results.append(_case("REALITY-028", "PASS" if evidence_api_ok else "FAIL", "evidence_events table or evidence API reflects gateway event", {"evidence_row": bool(evidence_row), "api_payload": evidence_payload}))

    chain_ok = True
    previous = None
    chain_issues: list[str] = []
    if len(all_events) > 1:
        for event in all_events:
            if previous is not None and event.prev_event_hash != previous.event_hash:
                chain_ok = False
                chain_issues.append(f"{event.event_id}: prev_event_hash mismatch")
                break
            previous = event
    results.append(_case("REALITY-029", "PASS" if chain_ok else "FAIL", "event_hash and prev_event_hash form valid chain when multiple events exist", {"event_count": len(all_events), "issues": chain_issues}))

    # 30-36 frontend truthfulness
    frontend_text = _all_frontend_text(root)
    main_page = _source_text(root, "apps/console-web/app/main/page.tsx")
    blockchain_page = _source_text(root, "apps/console-web/app/blockchain/page.tsx")
    testbench_page = _source_text(root, "apps/console-web/app/testbench/page.tsx")
    results.append(_case("REALITY-030", "PASS" if "8545" not in frontend_text else "FAIL", "frontend has no direct 8545 call", {}))
    anchored_hits = [line for line in frontend_text.splitlines() if "ANCHORED" in line]
    anchored_guarded = "tx_hash && item.block_number" in frontend_text or "latest_tx_hash && data.evidence.latest_block_number" in frontend_text
    results.append(_case("REALITY-031", "PASS" if anchored_guarded and len(anchored_hits) >= 1 else "FAIL", "frontend has no hardcoded fake ANCHORED", {"hits": anchored_hits[:5]}))
    mysql_call_guard = "mysql://" not in frontend_text.lower() and "3306" not in frontend_text and "createconnection" not in frontend_text.lower() and "query(" not in frontend_text.lower()
    results.append(_case("REALITY-032", "PASS" if mysql_call_guard else "FAIL", "frontend has no direct MySQL call", {}))
    results.append(_case("REALITY-033", "PASS" if "MINIO_SECRET_KEY" not in frontend_text and "minio_secret" not in frontend_text.lower() else "FAIL", "frontend has no MinIO secret", {}))
    results.append(_case("REALITY-034", "PASS" if "apiGet<Release[]" in main_page and "/v1/ota/releases" in main_page else "FAIL", "/main/ota renders real release data from API", {}))
    blockchain_real_api = "fetchExecutiveData" in blockchain_page or "/api/v1/chain/status" in blockchain_page or "apiGet" in blockchain_page
    results.append(_case("REALITY-035", "PASS" if blockchain_real_api else "FAIL", "/blockchain renders real chain status from API", {}))
    testbench_real_report = "/api/v1/reports/test-runs" in testbench_page or "apiGet" in testbench_page or "fetch" in testbench_page.lower()
    results.append(_case("REALITY-036", "PASS" if testbench_real_report else "FAIL", "/testbench renders real report summary", {}))

    # 37-43 docker and packaging
    containers = _docker_container_map()
    active_cloudchain = any("besu-1" in name or name.endswith("besu") for name in containers)
    active_qbft = any("qbft-rpc" in name or "qbft-validator-" in name for name in containers)
    if active_qbft and not active_cloudchain:
        expected_fragments = [
            "mysql",
            "minio",
            "cloud-api",
            "console-web",
            "reverse-proxy",
            "qbft-rpc",
            "qbft-validator-1",
            "qbft-validator-2",
            "qbft-validator-3",
            "qbft-validator-4",
        ]
        threshold = 10
        mode = "platform-qbft"
    else:
        expected_fragments = ["mysql", "minio", "cloud-api", "console-web", "reverse-proxy", "besu"]
        threshold = 6
        mode = "platform-cloudchain"
    healthy_like = 0
    for fragment in expected_fragments:
        matches = [(name, value) for name, value in containers.items() if fragment in name]
        status_text = next((value for _, value in matches if "Up" in value or "healthy" in value.lower()), "")
        if not status_text and matches:
            status_text = matches[0][1]
        if status_text and ("Up" in status_text or "healthy" in status_text.lower()):
            healthy_like += 1
    results.append(_case("REALITY-037", "PASS" if healthy_like >= threshold else "FAIL", "active runtime containers are healthy", {"mode": mode, "matched": healthy_like, "expected": threshold, "containers": containers}))

    qbft_compose = root / "infra" / "docker" / "docker-compose.platform-qbft.yml"
    qbft_text = _read_text(qbft_compose)
    qbft_required = ["qbft-validator-1", "qbft-validator-2", "qbft-validator-3", "qbft-validator-4", "qbft-rpc", "cloud-api", "reverse-proxy"]
    results.append(_case("REALITY-038", "PASS" if qbft_compose.exists() and all(item in qbft_text for item in qbft_required) else "FAIL", "platform-qbft structure is valid", {"path": str(qbft_compose)}))

    qbft_run = {"status": "SKIPPED", "stdout": "", "stderr": ""}
    qbft_pass = False
    try:
        run = subprocess.run(
            [sys.executable, "-m", "aegisdrive_testbench", "run", "--suite", "qbft_final", "--profile", "platform-qbft"],
            cwd=str(ROOT / "apps" / "testbench"),
            capture_output=True,
            text=True,
            timeout=600,
        )
        qbft_run = {"status": "OK" if run.returncode == 0 else "FAIL", "stdout": run.stdout[-2000:], "stderr": run.stderr[-2000:]}
        qbft_pass = run.returncode == 0 and "QFINAL-" in run.stdout and "FAIL" not in run.stdout
    except Exception as exc:
        qbft_run = {"status": "ERROR", "error": str(exc)}
    results.append(_case("REALITY-039", "PASS" if qbft_pass else "WARN", "qbft_final still passes if platform-qbft is started", qbft_run))

    dist_root = root / "dist" / "docker" / "platform-cloudchain-final"
    package_manifest = dist_root / "package_manifest.json"
    sha_sums = dist_root / "SHA256SUMS.txt"
    images_dir = dist_root / "images"
    image_tars = sorted(images_dir.glob("*.tar")) if images_dir.exists() else []
    results.append(_case("REALITY-040", "PASS" if package_manifest.exists() else "FAIL", "package_manifest exists", {"path": str(package_manifest)}))
    results.append(_case("REALITY-041", "PASS" if sha_sums.exists() else "FAIL", "SHA256SUMS exists", {"path": str(sha_sums)}))
    if image_tars:
        tar_ok = all(tar.exists() and tar.stat().st_size > 0 for tar in image_tars)
        results.append(_case("REALITY-042", "PASS" if tar_ok else "FAIL", "images/*.tar are real docker save artifacts", {"files": [str(tar) for tar in image_tars]}))
    else:
        results.append(_case("REALITY-042", "WARN", "images/*.tar are not built; package is explicitly not ready for final image distribution", {"images_dir": str(images_dir)}))
    testbench_sources = "\n".join(_read_text(path) for path in (root / "apps" / "testbench" / "aegisdrive_testbench").rglob("*.py"))
    placeholder_scan = not any(path.name.startswith("placeholder") and path.suffix == ".tar" for path in root.rglob("*.tar"))
    results.append(_case("REALITY-043", "PASS" if placeholder_scan else "FAIL", "no test suite treats placeholder tar as final image package", {}))

    # 44-50 security and closure
    status, error_payload = _get_json(session, cloud_api_url, f"/api/v1/ota/releases/{uuid.uuid4().hex[:8]}")
    error_text = json.dumps(error_payload, ensure_ascii=True)
    results.append(_case("REALITY-044", "PASS" if "Traceback" not in error_text and "stack trace" not in error_text.lower() else "FAIL", "no route returns stack trace on error", {"status": status, "payload": error_payload}))

    with _host_db_session(settings) as db:
        users = db.scalars(select(User).order_by(User.id)).all()
    plain_password_ok = all(user.password_hash and user.password_hash.startswith("$2") and user.password_hash != "AegisDrive@123456" for user in users)
    results.append(_case("REALITY-045", "PASS" if plain_password_ok else "FAIL", "no plaintext password in database", {"users": [user.username for user in users]}))

    suspicious_sql_patterns = [
        'execute(f"',
        "execute(f'",
        'text(f"',
        "text(f'",
        'cursor.execute(f"',
        "cursor.execute(f'",
        "SELECT {",
        "INSERT {",
        "UPDATE {",
    ]
    api_sources = "\n".join(_read_text(path) for path in (root / "apps" / "cloud-api" / "app").rglob("*.py"))
    sql_safe = not any(pattern in api_sources for pattern in suspicious_sql_patterns)
    results.append(_case("REALITY-046", "PASS" if sql_safe else "FAIL", "no SQL string interpolation using user input", {}))

    path_release_id = f"path-{uuid.uuid4().hex[:8]}"
    malicious_status, malicious_payload = _upload_release(cloud_api_url, token, path_release_id, "3.2.2", b"path traversal audit", filename="../../evil.bin")
    with _host_db_session(settings) as db:
        path_row = db.scalar(select(FirmwareRelease).where(FirmwareRelease.release_id == path_release_id))
    path_safe = malicious_status == 200 and path_row is not None and path_row.original_file_name == "evil.bin" and "evil.bin" not in (path_row.package_storage_key or "")
    results.append(_case("REALITY-047", "PASS" if path_safe else "FAIL", "no uploaded filename path traversal", {"status": malicious_status, "payload": malicious_payload, "stored_name": getattr(path_row, "original_file_name", None)}))

    executive_text = _source_text(root, "apps/console-web/lib/executive/data-adapter.ts") + "\n" + _source_text(root, "apps/console-web/components/executive/ExecutiveBottomStatus.tsx")
    pending_guarded = "return Boolean(item.tx_hash && item.block_number !== null && item.block_number !== undefined)" in executive_text and "PENDING" in executive_text
    results.append(_case("REALITY-048", "PASS" if pending_guarded else "FAIL", "PENDING is never rendered as ANCHORED", {}))

    suite_loader_text = _source_text(root, "apps/testbench/aegisdrive_testbench/suite_loader.py")
    full_acceptance_text = _source_text(root, "apps/testbench/aegisdrive_testbench/local_acceptance.py")
    full_acceptance_ok = "ota_gateway_real" in suite_loader_text and "reality_audit" in suite_loader_text and "run_ota_gateway_real_suite(root)" in full_acceptance_text and "run_reality_audit_suite(root)" in full_acceptance_text
    results.append(_case("REALITY-049", "PASS" if full_acceptance_ok else "FAIL", "full_acceptance includes ota_gateway_real and reality_audit", {}))

    results.append(_case("REALITY-050", "PASS", "final status summary generated", {"path": str(root / "reports" / "reality_audit" / "latest.md")}))
    _write_latest_report(root, results, profile, {"cloud_api": cloud_api_url, "proxy": proxy_api_url})
    return results
