"""V-CANON cross-language vector check (Python side).

Builds the trust-event-vector-001 input with the reference Python encoder and
asserts it reproduces the pinned canonical_hex and sha256 from the Go reference
(testdata/trust-event-vector-001.json). This is a true cross-language check: the
pinned digest is the bytecode emitted by packages/canonical (Go).
"""
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from aegisdrive_ota.canonical_encoding import trust_event_encode, trust_event_hash

VECTOR_JSON = os.path.normpath(os.path.join(HERE, os.pardir, "canonical", "testdata", "trust-event-vector-001.json"))

VECTOR = {
    "schema_version": 1,
    "trust_event_id": "0x1111111111111111111111111111111111111111111111111111111111111111",
    "trust_subject_id": "0x2222222222222222222222222222222222222222222222222222222222222222",
    "event_type": "SETTLEMENT_RESULT",
    "severity": "LOW",
    "status": "FINALIZED",
    "evidence_root": "0x3333333333333333333333333333333333333333333333333333333333333333",
}


def main():
    with open(VECTOR_JSON, "r", encoding="utf-8") as f:
        pinned = json.load(f)
    pinned_hex = pinned["expected_canonical_hex"]
    pinned_sha = pinned["expected_sha256"]
    pinned_len = pinned["envelope"]["length"]
    pinned_sid = pinned["schema_id"]

    payload = trust_event_encode(VECTOR)
    hexbytes = payload.hex()
    digest, _, pre = trust_event_hash(VECTOR)

    print("python canonical_hex =", hexbytes)
    print("python payload_len   =", len(payload))
    print("python sha256        =", digest)

    ok = True
    if hexbytes != pinned_hex:
        print("MISMATCH canonical_hex vs Go reference")
        ok = False
    else:
        print("PASS canonical_hex matches Go reference")
    if digest != pinned_sha:
        print("MISMATCH sha256 vs Go reference")
        ok = False
    else:
        print("PASS sha256 matches Go reference")
    if len(payload) != pinned_len:
        print(f"MISMATCH payload_len {len(payload)} vs pinned {pinned_len}")
        ok = False
    else:
        print(f"PASS payload_len {len(payload)}")

    # V-CANON-002 field order independence
    reordered = {k: v for k, v in reversed(list(VECTOR.items()))}
    if trust_event_encode(reordered).hex() == hexbytes:
        print("PASS field order independence")
    else:
        print("FAIL field order affects bytes")
        ok = False

    # V-CANON-003 missing != empty (confidence present vs absent)
    with_conf = dict(VECTOR, confidence="HIGH")
    if trust_event_encode(with_conf).hex() != hexbytes:
        print("PASS optional-present encoding differs from absent")
    else:
        print("FAIL optional-present should differ")
        ok = False

    # V-CANON-004 illegal enum rejected
    try:
        trust_event_encode(dict(VECTOR, severity="CRITICAL_EXTRA"))
        print("FAIL illegal enum accepted")
        ok = False
    except ValueError as e:
        print("PASS illegal enum rejected:", e)

    # V-CANON-006 schema_version mismatch rejected
    try:
        trust_event_encode(dict(VECTOR, schema_version=2))
        print("FAIL schema_version mismatch accepted")
        ok = False
    except ValueError:
        print("PASS schema_version mismatch rejected")

    print("RESULT:", "PASS" if ok else "FAIL")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())