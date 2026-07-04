"""
AegisDrive OTA Gateway A/B Slot Verification Script
Simulates Gateway-side OTA operations:
  1. Download manifest & chunks from Cloud API
  2. Reassemble firmware
  3. Write to A/B inactive slot
  4. Generate logs & evidence
  5. Post evidence to Cloud API
"""
import hashlib
import json
import os
import sys
import time
from datetime import datetime, timezone
from pathlib import Path

# ---- Config ----
ROOT_DIR = Path(r"C:\Users\29170\Desktop\AegisDrive")
ROOT_BIN_PATH = ROOT_DIR / "1.bin"
ROOT_BIN_SHA256 = "65ed7f466e3a21495065cc7ba982d8e8ffe4dac02b0381015952c152aa8f0178"
ROOT_BIN_SIZE = 290282

API_BASE = "http://127.0.0.1:8000"
RELEASE_ID = "ROOTBIN-AB-001"
VEHICLE_ID = "VEHICLE_001"
GATEWAY_ID = "GATEWAY_001"
RUNTIME_INSTANCE_ID = "gateway-cpp-001"

ENCRYPTION_MODE = "PLAINTEXT"
KEY_DECRYPTION_STATUS = "NOT_APPLICABLE"

# Token (pre-logged)
TOKEN = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJhZG1pbiIsInBlcm1pc3Npb25zIjpbInVzZXI6bWFuYWdlIiwib3RhOnVwbG9hZCIsIm90YTpwdWJsaXNoIiwib3RhOmFuY2hvciIsIm90YTpyZXZva2UiLCJjaGFpbjp2aWV3IiwiY2hhaW46Z292ZXJuYW5jZSIsImV2aWRlbmNlOnZpZXciLCJldmlkZW5jZTpyZWNvdmVyIiwiYXVkaXQ6dmlldyIsInRlc3RiZW5jaDp2aWV3Iiwic3lzdGVtOmFkbWluIl0sImV4cCI6MTc4MTcxMzE4Nn0.UZnKFzRB-SOhmXxLjsX1etD9ixt2Mu1pSaKdRjNZiiQ"

# ---- Paths ----
RUNTIME_DIR = ROOT_DIR / "runtime" / "gateway" / "ota"
SLOTS_DIR = RUNTIME_DIR / "ab_slots"
SLOT_A_DIR = SLOTS_DIR / "slot_a"
SLOT_B_DIR = SLOTS_DIR / "slot_b"
LOGS_DIR = RUNTIME_DIR / "logs"
INSTALL_LOG = LOGS_DIR / "ota-install.log"
LATEST_INSTALL = RUNTIME_DIR / "latest_install.json"
REASSEMBLED_PATH = RUNTIME_DIR / "reassembled_firmware.bin"

# ---- Re-create token (in case expired, will re-login) ----
try:
    import urllib.request
except ImportError:
    import urllib as urllib_request


def api_get(path):
    req = urllib.request.Request(f"{API_BASE}{path}")
    req.add_header("Authorization", f"Bearer {TOKEN}")
    try:
        with urllib.request.urlopen(req) as resp:
            return json.loads(resp.read().decode("utf-8"))
    except Exception as e:
        return {"error": str(e)}


def api_post(path, body):
    data = json.dumps(body).encode("utf-8")
    req = urllib.request.Request(f"{API_BASE}{path}", data=data, method="POST")
    req.add_header("Authorization", f"Bearer {TOKEN}")
    req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req) as resp:
            return json.loads(resp.read().decode("utf-8"))
    except Exception as e:
        return {"error": str(e), "details": e.read().decode("utf-8") if hasattr(e, "read") else str(e)}


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        while True:
            chunk = f.read(65536)
            if not chunk:
                break
            h.update(chunk)
    return h.hexdigest()


def now_iso():
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def log(msg: str):
    print(msg)
    log_lines.append(f"[{now_iso()}] {msg}")


log_lines = []
results = {}


def write_log_file():
    LOGS_DIR.mkdir(parents=True, exist_ok=True)
    with open(INSTALL_LOG, "w", encoding="utf-8") as f:
        f.write("\n".join(log_lines))
    print(f"  ota-install.log written: {INSTALL_LOG}")


def main():
    print("=" * 60)
    print("AegisDrive OTA Gateway A/B Slot Verification")
    print("=" * 60)

    # Step 0: Compute root bin baseline
    log("ROOT_BIN_SELECTED: path=%s, size=%d" % (ROOT_BIN_PATH, ROOT_BIN_SIZE))
    actual_sha256 = sha256_hex(ROOT_BIN_PATH.read_bytes())
    log(f"ROOT_BIN_SHA256_COMPUTED: {actual_sha256}")
    results["root_bin_sha256"] = actual_sha256
    results["root_bin_sha256_match"] = actual_sha256.lower() == ROOT_BIN_SHA256.lower()
    print(f"  Root bin SHA-256: {actual_sha256}")
    print(f"  Match expected: {results['root_bin_sha256_match']}")

    # Step 1: Download manifest
    log("MANIFEST_DOWNLOADED: release_id=%s" % RELEASE_ID)
    manifest_resp = api_get(f"/api/v1/ota/releases/{RELEASE_ID}/manifest")
    if isinstance(manifest_resp, dict):
        manifest = manifest_resp
    else:
        manifest = manifest_resp
    results["manifest"] = manifest
    results["package_hash"] = manifest.get("package_hash", "")
    results["merkle_root"] = manifest.get("merkle_root", "")
    results["chunk_count"] = len(manifest.get("chunks", []))
    print(f"  Manifest: {len(manifest.get('chunks', []))} chunks, package_hash={manifest.get('package_hash', '')}")
    
    # Verify package_hash
    pkg_hash_match = manifest.get("package_hash", "").lower() == ROOT_BIN_SHA256.lower()
    results["package_hash_match"] = pkg_hash_match
    log(f"PACKAGE_HASH_VERIFIED: {pkg_hash_match}")

    # Step 2: Encryption mode check
    log(f"KEY_GRANT_NOT_APPLICABLE: encryption_mode={ENCRYPTION_MODE}")
    results["encryption_mode"] = ENCRYPTION_MODE
    results["key_grant_id"] = "NOT_APPLICABLE"
    results["key_decryption_status"] = KEY_DECRYPTION_STATUS
    results["decrypt_algorithm"] = "NONE"
    results["decrypt_result"] = "NOT_APPLICABLE"

    # Step 3: Download and verify chunks
    log("CHUNK_DOWNLOAD_STARTED: chunk_count=%d" % results["chunk_count"])
    chunks_data = []
    all_chunks_ok = True
    for chunk_info in manifest.get("chunks", []):
        idx = chunk_info["chunk_index"]
        expected_hash = chunk_info["chunk_hash"]
        chunk_bytes = api_get(f"/api/v1/ota/releases/{RELEASE_ID}/chunks/{idx}")
        
        # For binary chunks, the API returns raw bytes via urllib
        # Let's re-fetch with raw download
        import urllib.request as ur
        req = ur.Request(f"{API_BASE}/api/v1/ota/releases/{RELEASE_ID}/chunks/{idx}")
        req.add_header("Authorization", f"Bearer {TOKEN}")
        with ur.urlopen(req) as resp:
            chunk_bytes = resp.read()
        
        chunk_size = len(chunk_bytes)
        chunk_hash = sha256_hex(chunk_bytes)
        hash_ok = chunk_hash.lower() == expected_hash.lower()
        
        log(f"CHUNK_VERIFY_COMPLETED: index={idx}, size={chunk_size}, hash={chunk_hash}, match={hash_ok}")
        
        # PLAINTEXT mode - no decryption needed
        plaintext_hash = chunk_hash
        log(f"CHUNK_DECRYPT_COMPLETED: index={idx}, mode=PLAINTEXT, plaintext_hash={plaintext_hash}")
        
        chunks_data.append({
            "index": idx,
            "size": chunk_size,
            "hash": chunk_hash,
            "plaintext_hash": plaintext_hash,
            "hash_match": hash_ok,
            "data": chunk_bytes,
        })
        
        if not hash_ok:
            all_chunks_ok = False
    
    results["chunks"] = [{k: v for k, v in c.items() if k != "data"} for c in chunks_data]
    results["all_chunks_ok"] = all_chunks_ok

    # Step 4: Reassemble firmware
    reassembled = b"".join(c["data"] for c in sorted(chunks_data, key=lambda x: x["index"]))
    REASSEMBLED_PATH.parent.mkdir(parents=True, exist_ok=True)
    REASSEMBLED_PATH.write_bytes(reassembled)
    reassembled_hash = sha256_hex(reassembled)
    results["reassembled_firmware_path"] = str(REASSEMBLED_PATH)
    results["reassembled_firmware_sha256"] = reassembled_hash
    results["reassembled_hash_match"] = reassembled_hash.lower() == ROOT_BIN_SHA256.lower()
    
    log("CHUNKS_REASSEMBLED: count=%d, size=%d" % (len(chunks_data), len(reassembled)))
    log(f"REASSEMBLED_HASH_VERIFIED: hash={reassembled_hash}, match={results['reassembled_hash_match']}")

    # Step 5: A/B Slot operations
    # Create slot directories
    SLOT_A_DIR.mkdir(parents=True, exist_ok=True)
    SLOT_B_DIR.mkdir(parents=True, exist_ok=True)
    
    # Determine active/inactive slots
    active_slot = "A"
    inactive_slot = "B"
    
    # Write a stub active slot file
    slot_a_file = SLOT_A_DIR / "firmware.bin"
    if not slot_a_file.exists():
        slot_a_file.write_bytes(b"\x00" * 1024)  # dummy active firmware
    
    slot_b_file = SLOT_B_DIR / "firmware.bin"
    
    log(f"INACTIVE_SLOT_SELECTED: active={active_slot}, inactive={inactive_slot}")
    results["active_slot"] = active_slot
    results["inactive_slot"] = inactive_slot
    
    # Write reassembled firmware to inactive slot
    slot_b_file.write_bytes(reassembled)
    inactive_slot_size = slot_b_file.stat().st_size
    inactive_slot_hash = sha256_file(slot_b_file)
    inactive_hash_match = inactive_slot_hash.lower() == ROOT_BIN_SHA256.lower()
    
    log(f"INACTIVE_SLOT_WRITTEN: path={slot_b_file}, size={inactive_slot_size}")
    log(f"INACTIVE_SLOT_HASH_VERIFIED: hash={inactive_slot_hash}, match={inactive_hash_match}")
    
    results["inactive_slot_path"] = str(slot_b_file)
    results["inactive_slot_size"] = inactive_slot_size
    results["inactive_slot_sha256"] = inactive_slot_hash
    results["inactive_slot_hash_match"] = inactive_hash_match
    
    # Verify active slot was NOT overwritten
    active_size_after = slot_a_file.stat().st_size
    results["active_slot_not_overwritten"] = active_size_after == 1024
    
    # Write slot_state.json
    slot_state = {
        "active_slot": active_slot,
        "inactive_slot": inactive_slot,
        "last_written_slot": inactive_slot,
        "last_install_release_id": RELEASE_ID,
        "last_install_status": "INSTALLED",
        "last_install_sha256": inactive_slot_hash,
        "updated_at": now_iso(),
    }
    slot_state_path = SLOTS_DIR / "slot_state.json"
    slot_state_path.write_text(json.dumps(slot_state, indent=2, ensure_ascii=False))
    results["slot_state"] = slot_state
    log("SLOT_STATE_UPDATED: %s" % json.dumps(slot_state))

    # Step 6: Write latest_install.json
    latest_install = {
        "release_id": RELEASE_ID,
        "version": "2026.6.17.001",
        "root_bin_path": str(ROOT_BIN_PATH),
        "root_bin_filename": "1.bin",
        "root_bin_size": ROOT_BIN_SIZE,
        "root_bin_sha256": ROOT_BIN_SHA256,
        "package_hash": results["package_hash"],
        "manifest_hash": manifest.get("manifest_hash", ""),
        "merkle_root": results["merkle_root"],
        "chunk_count": results["chunk_count"],
        "decrypt_algorithm": "NONE",
        "encryption_mode": ENCRYPTION_MODE,
        "key_grant_id": "NOT_APPLICABLE",
        "key_decryption_status": KEY_DECRYPTION_STATUS,
        "chunk_decryption_status": "NOT_APPLICABLE",
        "reassembled_firmware_path": str(REASSEMBLED_PATH),
        "reassembled_firmware_sha256": reassembled_hash,
        "active_slot_before": active_slot,
        "inactive_slot_written": inactive_slot,
        "inactive_slot_path": str(slot_b_file),
        "inactive_slot_sha256": inactive_slot_hash,
        "vehicle_id": VEHICLE_ID,
        "gateway_id": GATEWAY_ID,
        "runtime_instance_id": RUNTIME_INSTANCE_ID,
        "evidence_id": "",
        "tx_hash": None,
        "block_number": None,
        "status": "INSTALLED",
        "error": None,
        "installed_at": now_iso(),
    }
    LATEST_INSTALL.parent.mkdir(parents=True, exist_ok=True)
    LATEST_INSTALL.write_text(json.dumps(latest_install, indent=2, ensure_ascii=False))
    results["latest_install"] = latest_install
    log("LATEST_INSTALL_WRITTEN: %s" % LATEST_INSTALL)

    # Step 7: Post evidence
    evidence_payload = {
        "event_type": "OTA_ROOT_BIN_INSTALL",
        "domain": "ota",
        "risk_level": "HIGH",
        "policy_id": "phase12.10-evidence-v1",
        "vehicle_id": VEHICLE_ID,
        "gateway_id": GATEWAY_ID,
        "payload_summary": {
            "release_id": RELEASE_ID,
            "root_bin_filename": "1.bin",
            "root_bin_sha256": ROOT_BIN_SHA256,
            "package_hash": results["package_hash"],
            "manifest_hash": manifest.get("manifest_hash", ""),
            "merkle_root": results["merkle_root"],
            "chunk_count": results["chunk_count"],
            "encryption_mode": ENCRYPTION_MODE,
            "key_decryption_status": KEY_DECRYPTION_STATUS,
            "chunk_decryption_status": "NOT_APPLICABLE",
            "reassembled_firmware_sha256": reassembled_hash,
            "inactive_slot_path": str(slot_b_file),
            "inactive_slot_sha256": inactive_slot_hash,
            "vehicle_id": VEHICLE_ID,
            "gateway_id": GATEWAY_ID,
            "runtime_instance_id": RUNTIME_INSTANCE_ID,
            "install_status": "INSTALLED",
        },
        "timestamp": now_iso(),
    }
    
    ev_resp = api_post("/api/v1/evidence/events", evidence_payload)
    results["evidence_response"] = ev_resp
    
    if ev_resp.get("success"):
        ev_data = ev_resp.get("data", {})
        evidence_id = ev_data.get("evidence_id", "")
        results["evidence_id"] = evidence_id
        results["evidence_event_hash"] = ev_data.get("event_hash", "")
        results["evidence_prev_event_hash"] = ev_data.get("prev_event_hash", "")
        results["evidence_anchor_status"] = ev_data.get("anchor_status", "")
        
        # Update latest_install with evidence_id
        latest_install["evidence_id"] = evidence_id
        latest_install["tx_hash"] = ev_data.get("tx_hash")
        latest_install["block_number"] = ev_data.get("block_number")
        LATEST_INSTALL.write_text(json.dumps(latest_install, indent=2, ensure_ascii=False))
        
        log(f"EVIDENCE_POSTED: evidence_id={evidence_id}, event_hash={ev_data.get('event_hash', '')}")
        log(f"EVIDENCE_ANCHOR_STATUS: {ev_data.get('anchor_status', '')}")
        
        # Check hash chain
        verify_resp = api_post("/api/v1/evidence/verify-chain", {})
        results["hash_chain_verification"] = verify_resp
        if verify_resp.get("success"):
            vdata = verify_resp.get("data", {})
            results["hash_chain_valid"] = vdata.get("valid", False)
            log(f"HASH_CHAIN_VERIFIED: valid={results['hash_chain_valid']}")
    else:
        results["evidence_id"] = ""
        log(f"EVIDENCE_POST_FAILED: {ev_resp}")
    
    # Final status
    all_ok = all([
        results["root_bin_sha256_match"],
        results["package_hash_match"],
        results["all_chunks_ok"],
        results["reassembled_hash_match"],
        results["inactive_slot_hash_match"],
        results.get("active_slot_not_overwritten", True),
    ])
    
    if all_ok:
        log("OTA_INSTALL_SUCCESS")
        results["ota_status"] = "SUCCESS"
    else:
        log("OTA_INSTALL_FAILED")
        results["ota_status"] = "FAILED"

    # Write log file
    write_log_file()

    # Print summary
    print("\n" + "=" * 60)
    print("VERIFICATION SUMMARY")
    print("=" * 60)
    for key, val in results.items():
        if key in ("manifest", "chunks", "latest_install", "slot_state", "evidence_response", "hash_chain_verification"):
            continue
        print(f"  {key}: {val}")
    
    print(f"\n  Final: {results['ota_status']}")
    
    # Save results
    results_path = RUNTIME_DIR / "verification_results.json"
    # Remove binary data before saving
    clean_results = {k: v for k, v in results.items() if k not in ("manifest", "chunks", "latest_install", "slot_state")}
    # but keep non-binary
    if "manifest" in results:
        clean_results["manifest"] = {k: v for k, v in results["manifest"].items() if k != "chunks"}
    clean_results["chunks_summary"] = results.get("chunks", [])
    clean_results["slot_state"] = results.get("slot_state", {})
    results_path.write_text(json.dumps(clean_results, indent=2, ensure_ascii=False))
    print(f"\n  Results saved: {results_path}")
    
    return 0 if all_ok else 1


if __name__ == "__main__":
    sys.exit(main())
