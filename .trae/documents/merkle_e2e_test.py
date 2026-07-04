#!/usr/bin/env python3
"""Evidence Merkle Tree E2E API verification."""
import json
import urllib.request
import urllib.error
import sys

CLOUD_API = "http://127.0.0.1:8000"
NEW_BATCH = "BATCH-1783152559510010688-evidence-worker"
NEW_EVIDENCE = "26b040d0-6b6a-4705-bea4-ea847678ac50"
LEGACY_BATCH = "BATCH-1783146994413174064-evidence-worker"
LEGACY_EVIDENCE = "e5633dc6-7e20-4974-b8c2-36446a9b1f91"


def http_json(url, method="GET", body=None, token=None):
    h = {"Content-Type": "application/json"}
    if token:
        h["Authorization"] = f"Bearer {token}"
    data = json.dumps(body).encode() if body else None
    req = urllib.request.Request(url, data=data, headers=h, method=method)
    try:
        resp = urllib.request.urlopen(req, timeout=30)
        return resp.status, json.loads(resp.read())
    except urllib.error.HTTPError as e:
        body_text = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(body_text)
        except Exception:
            return e.code, {"raw": body_text}
    except Exception as e:
        return -1, {"error": str(e)}


def main():
    print("=" * 70)
    print("Evidence Merkle Tree E2E API Verification")
    print("=" * 70)

    # Step 1: Login
    print("\n[1] Admin login")
    code, r = http_json(f"{CLOUD_API}/api/v1/auth/login", "POST",
                        {"username": "admin", "password": "aegisdrive_admin_2025"})
    if code != 200 or "data" not in r:
        print(f"  FAIL login: {code} {r}")
        sys.exit(1)
    token = r["data"]["access_token"]
    print(f"  OK token (len={len(token)})")

    # Step 2: verify-integrity on new batch
    print(f"\n[2] POST /api/v1/evidence/batches/{NEW_BATCH}/verify-integrity (NEW batch)")
    code, r = http_json(
        f"{CLOUD_API}/api/v1/evidence/batches/{NEW_BATCH}/verify-integrity",
        "POST", {}, token)
    print(f"  HTTP {code}")
    print(f"  Response: {json.dumps(r, indent=2)}")
    body = r.get("data", r) if isinstance(r, dict) else {}
    off_merkle_ok = body.get("off_chain_merkle_ok", False)
    proofs_ok = body.get("proofs_ok", False)
    is_legacy = body.get("is_legacy", True)
    on_chain_checked = body.get("on_chain_checked", False)
    print(f"  is_legacy={is_legacy}, off_chain_merkle_ok={off_merkle_ok}, proofs_ok={proofs_ok}, on_chain_checked={on_chain_checked}")
    if not (off_merkle_ok and proofs_ok and not is_legacy):
        print("  FAIL new batch verify-integrity")
        sys.exit(2)
    print("  PASS new batch verify-integrity")

    # Step 3: merkle-proof on new batch
    print(f"\n[3] GET /api/v1/evidence/batches/{NEW_BATCH}/events/{NEW_EVIDENCE}/merkle-proof")
    code, r = http_json(
        f"{CLOUD_API}/api/v1/evidence/batches/{NEW_BATCH}/events/{NEW_EVIDENCE}/merkle-proof",
        "GET", None, token)
    print(f"  HTTP {code}")
    print(f"  Response: {json.dumps(r, indent=2)}")
    body = r.get("data", r) if isinstance(r, dict) else {}
    leaf_hash = body.get("leaf_hash", "")
    leaf_index = body.get("leaf_index", -1)
    proof = body.get("proof", [])
    merkle_root = body.get("merkle_root", "")
    print(f"  leaf_hash len={len(leaf_hash)}, leaf_index={leaf_index}, proof len={len(proof)}, merkle_root len={len(merkle_root)}")
    if not (leaf_hash and proof is not None and merkle_root):
        print("  FAIL merkle-proof response missing fields")
        sys.exit(3)
    print("  PASS merkle-proof")

    # Step 4: verify-proof on new batch
    print(f"\n[4] POST /api/v1/evidence/batches/{NEW_BATCH}/events/{NEW_EVIDENCE}/verify-proof")
    code, r = http_json(
        f"{CLOUD_API}/api/v1/evidence/batches/{NEW_BATCH}/events/{NEW_EVIDENCE}/verify-proof",
        "POST", {}, token)
    print(f"  HTTP {code}")
    print(f"  Response: {json.dumps(r, indent=2)}")
    body = r.get("data", r) if isinstance(r, dict) else {}
    verified = body.get("verified", False)
    print(f"  verified={verified}")
    if not verified:
        print("  FAIL verify-proof")
        sys.exit(4)
    print("  PASS verify-proof")

    # Step 5: verify-integrity on legacy batch
    print(f"\n[5] POST /api/v1/evidence/batches/{LEGACY_BATCH}/verify-integrity (LEGACY batch)")
    code, r = http_json(
        f"{CLOUD_API}/api/v1/evidence/batches/{LEGACY_BATCH}/verify-integrity",
        "POST", {}, token)
    print(f"  HTTP {code}")
    print(f"  Response: {json.dumps(r, indent=2)}")
    body = r.get("data", r) if isinstance(r, dict) else {}
    is_legacy = body.get("is_legacy", False)
    off_chain_legacy_ok = body.get("off_chain_legacy_ok", False)
    print(f"  is_legacy={is_legacy}, off_chain_legacy_ok={off_chain_legacy_ok}")
    if not (is_legacy and off_chain_legacy_ok):
        print("  FAIL legacy batch verify-integrity")
        sys.exit(5)
    print("  PASS legacy batch verify-integrity")

    # Step 6: merkle-proof on legacy batch MUST return clear error
    print(f"\n[6] GET /api/v1/evidence/batches/{LEGACY_BATCH}/events/{LEGACY_EVIDENCE}/merkle-proof (LEGACY)")
    code, r = http_json(
        f"{CLOUD_API}/api/v1/evidence/batches/{LEGACY_BATCH}/events/{LEGACY_EVIDENCE}/merkle-proof",
        "GET", None, token)
    print(f"  HTTP {code}")
    print(f"  Response: {json.dumps(r, indent=2)}")
    if code == 200:
        print("  FAIL legacy batch should not return 200 for merkle-proof")
        sys.exit(6)
    msg = json.dumps(r).lower()
    if "legacy" not in msg and "no merkle proof" not in msg:
        print(f"  FAIL legacy batch error message must mention legacy / no merkle proof")
        sys.exit(7)
    print("  PASS legacy batch merkle-proof returns expected error")

    print("\n" + "=" * 70)
    print("ALL E2E API TESTS PASSED")
    print("=" * 70)


if __name__ == "__main__":
    main()
