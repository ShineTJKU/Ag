"""
Task 8: Evidence / Hash Chain / Anchor Verification
=====================================================
Tests the Go Cloud API evidence anchor and hash chain endpoints.
"""

import requests
import json
import sys

BASE_URL = "http://127.0.0.1:8000"
USERNAME = "admin"
PASSWORD = "AegisDrive@123456"
EVIDENCE_ID = "78f80583-fb07-4898-84f3-0aec7c4fc1da"

passed = 0
failed = 0


def check(name: str, condition: bool, detail: str = "") -> bool:
    global passed, failed
    if condition:
        print(f"  [PASS] {name}")
        passed += 1
        return True
    else:
        print(f"  [FAIL] {name} — {detail}")
        failed += 1
        return False


def main():
    global passed, failed
    print("=" * 70)
    print("Task 8: Evidence / Hash Chain / Anchor Verification")
    print("=" * 70)

    # ------------------------------------------------------------------
    # Step 1: Login
    # ------------------------------------------------------------------
    print("\n[1] Login to Go Cloud API...")
    resp = requests.post(
        f"{BASE_URL}/api/v1/auth/login",
        json={"username": USERNAME, "password": PASSWORD},
        timeout=10,
    )
    check("POST /api/v1/auth/login → HTTP 200", resp.status_code == 200, f"got {resp.status_code}")
    data = resp.json()
    token = data.get("data", {}).get("token", "") or data.get("token", "")
    check("Token is non-empty", len(token) > 0, f"token={token[:20]}...")
    print(f"  Token prefix: {token[:40]}...")

    headers = {
        "Authorization": f"Bearer {token}",
        "Content-Type": "application/json",
    }

    # ------------------------------------------------------------------
    # Step 2: List evidence events
    # ------------------------------------------------------------------
    print("\n[2] List evidence events...")
    resp = requests.get(f"{BASE_URL}/api/v1/evidence/events", headers=headers, timeout=10)
    check("GET /api/v1/evidence/events → HTTP 200", resp.status_code == 200, f"got {resp.status_code}")
    events_data = resp.json()
    # The response wrapper might have "data" key
    events = events_data.get("data", events_data)
    if isinstance(events, dict) and "events" in events:
        events = events["events"]
    if not isinstance(events, list):
        events = [events] if events else []
    check("Event count > 0", len(events) > 0, f"got {len(events)} events")
    print(f"  Total events: {len(events)}")

    # Show first and target event details
    for ev in events:
        eid = ev.get("evidence_id", "")
        if eid == EVIDENCE_ID:
            print(f"  Target event found: {eid}")
            print(f"    event_type={ev.get('event_type')}, entity_type={ev.get('entity_type')}")
            print(f"    current_hash={ev.get('current_hash', '')[:40]}...")
            print(f"    previous_hash={ev.get('previous_hash', '')[:40]}...")
            check("Has current_hash", bool(ev.get("current_hash")), "missing current_hash")
            # previous_hash may be empty for first event in chain
            prev = ev.get("previous_hash", "")
            check("Has previous_hash field", "previous_hash" in ev, "missing previous_hash field")
            if prev:
                print(f"    prev_hash is non-empty ✓")
            else:
                print(f"    prev_hash is empty (may be first in chain)")

    # ------------------------------------------------------------------
    # Step 3: Get specific evidence event
    # ------------------------------------------------------------------
    print(f"\n[3] Get evidence event: {EVIDENCE_ID}...")
    resp = requests.get(
        f"{BASE_URL}/api/v1/evidence/events/{EVIDENCE_ID}", headers=headers, timeout=10
    )
    check("GET /api/v1/evidence/events/{id} → HTTP 200", resp.status_code == 200, f"got {resp.status_code}")
    ev = resp.json().get("data", resp.json())
    print(f"  evidence_id: {ev.get('evidence_id')}")
    print(f"  event_type:  {ev.get('event_type')}")
    print(f"  entity_type: {ev.get('entity_type')}")
    print(f"  entity_id:   {ev.get('entity_id')}")
    print(f"  actor:       {ev.get('actor')}")
    print(f"  current_hash:  {ev.get('current_hash', '')[:60]}...")
    print(f"  previous_hash: {ev.get('previous_hash', '')[:60]}...")

    check("event_hash (current_hash) is present", bool(ev.get("current_hash")), "missing")
    check("prev_event_hash is present as field", "previous_hash" in ev, "field missing from response")
    # previous_hash might be empty for first event in chain
    prev_hash = ev.get("previous_hash", "")
    if prev_hash:
        check("prev_event_hash is non-empty", True, "")
    else:
        print(f"  [INFO] previous_hash is empty — this may be the first event in the hash chain")

    # ------------------------------------------------------------------
    # Step 4: Trigger evidence anchor
    # ------------------------------------------------------------------
    print(f"\n[4] Trigger evidence anchor for {EVIDENCE_ID}...")
    resp = requests.post(
        f"{BASE_URL}/api/v1/evidence/anchor",
        json={"evidence_id": EVIDENCE_ID},
        headers=headers,
        timeout=15,
    )
    check("POST /api/v1/evidence/anchor → HTTP 200", resp.status_code == 200, f"got {resp.status_code}")
    anchor_data = resp.json().get("data", resp.json())
    print(f"  Response: {json.dumps(anchor_data, indent=2)}")

    anchor_status = anchor_data.get("anchor_status", "")
    check("anchor_status is present", bool(anchor_status), "missing")
    print(f"  anchor_status: {anchor_status}")

    # Check tx_hash
    tx_hash = anchor_data.get("tx_hash", "")
    check("tx_hash is present in response", "tx_hash" in anchor_data, "field missing")
    check("tx_hash is not null", tx_hash is not None, "tx_hash is None")
    check("tx_hash is not empty", tx_hash != "", "tx_hash is empty string")
    if tx_hash and tx_hash != "":
        # The current implementation hardcodes tx_hash to "0x0" which is a fake value
        is_fake = tx_hash == "0x0" or tx_hash == "0x0000"
        check("tx_hash is not fake (not 0x0)", not is_fake, f"tx_hash={tx_hash} appears fake/placeholder")
    print(f"  tx_hash: {tx_hash}")

    # Check block_number
    block_number = anchor_data.get("block_number")
    check("block_number is present", "block_number" in anchor_data, "field missing")
    check("block_number is not null", block_number is not None, "block_number is None")
    if block_number is not None:
        # The code sets block_number = int64(0) on success — a placeholder
        is_zero = block_number == 0 or block_number == "0" or block_number == "0x0"
        check("block_number is non-zero", not is_zero, f"block_number={block_number} appears placeholder")
    print(f"  block_number: {block_number}")

    # ------------------------------------------------------------------
    # Step 5: Verify hash chain
    # ------------------------------------------------------------------
    print("\n[5] Verify hash chain...")
    resp = requests.post(
        f"{BASE_URL}/api/v1/evidence/verify-chain",
        headers=headers,
        timeout=10,
    )
    check("POST /api/v1/evidence/verify-chain → HTTP 200", resp.status_code == 200, f"got {resp.status_code}")
    vc_data = resp.json().get("data", resp.json())
    print(f"  Response: {json.dumps(vc_data)}")

    chain_valid = vc_data.get("chain_valid", False)
    check("chain_valid is True", chain_valid is True, f"chain_valid={chain_valid}")

    # ------------------------------------------------------------------
    # Step 6: Get event again after anchor
    # ------------------------------------------------------------------
    print(f"\n[6] Get evidence event again after anchor...")
    resp = requests.get(
        f"{BASE_URL}/api/v1/evidence/events/{EVIDENCE_ID}", headers=headers, timeout=10
    )
    check("GET /api/v1/evidence/events/{id} → HTTP 200", resp.status_code == 200, f"got {resp.status_code}")
    ev2 = resp.json().get("data", resp.json())

    # Note: The GetEvent query doesn't include anchor_status in SELECT,
    # so the field may not appear. We check what's available.
    print(f"  evidence_id: {ev2.get('evidence_id')}")
    current_hash = ev2.get("current_hash", "")
    print(f"  current_hash: {current_hash[:60]}...")

    # anchor_status may or may not be in the GetEvent response
    if "anchor_status" in ev2:
        ans = ev2.get("anchor_status", "")
        print(f"  anchor_status in response: {ans}")
        check("anchor_status is ANCHORED", ans.upper() == "ANCHORED", f"got '{ans}'")
    else:
        print(f"  [INFO] anchor_status field not in GetEvent response (not selected by query)")

    # ------------------------------------------------------------------
    # Summary
    # ------------------------------------------------------------------
    print("\n" + "=" * 70)
    print(f"RESULTS: {passed} PASS / {failed} FAIL / {passed + failed} TOTAL")
    print("=" * 70)

    if failed > 0:
        sys.exit(1)
    else:
        sys.exit(0)


if __name__ == "__main__":
    main()
