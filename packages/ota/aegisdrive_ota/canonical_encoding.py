"""AEGIS-DETERMINISTIC-CBOR-V1 reference implementation (Python).

Mirrors packages/canonical (Go) byte-for-byte so a single logical object yields
the same canonical bytes and HashEnvelope digest across Go / Python / Solidity /
C++ (V-CANON-001).

Profile guarantees (05 canonical-encoding.md):
  * deterministic bytes for a given logical value
  * map keys sorted by canonical bytewise order of their encoded keys
  * no floats
  * enums mapped to fixed integers (V-CANON-004)
  * missing fields differ from present-but-empty fields (V-CANON-003)
  * envelope hash:
        H( domain || schema_id || schema_version || algorithm_id || length || bytes )
    with all integer envelope fields as uint64 big-endian.
"""
import hashlib
import struct
from typing import Dict, List, Optional, Tuple

CANONICAL_ENCODING_PROFILE = "AEGIS-DETERMINISTIC-CBOR-V1"

# enum fixed integer mappings (frozen)
ENUM_MAPS = {
    "severity": {"INFO": 1, "LOW": 2, "MEDIUM": 3, "HIGH": 4, "CRITICAL": 5},
    "status": {"PROVISIONAL": 1, "VALIDATED": 2, "FINALIZED": 3, "REJECTED": 4, "REVERSED": 5},
    "decision": {"ALLOW": 1, "ALLOW_WITH_LIMITS": 2, "REQUIRE_STEP_UP": 3,
                 "REQUIRE_MULTI_DOMAIN_APPROVAL": 4, "DENY": 5, "FREEZE": 6},
    "direction": {"SENT": 1, "RECEIVED": 2},
    "confidence": {"LOW": 1, "MEDIUM": 2, "HIGH": 3},
    "legitimacyStatus": {"UNVERIFIED": 1, "ELIGIBLE": 2, "CONDITIONAL": 3,
                         "SUSPENDED": 4, "REVOKED": 5, "EXPIRED": 6,
                         "DISPUTED": 7, "CLOSED": 8},
}

CANONICAL_ALGO_SHA256 = 1


def _head(mt: int, value: int) -> bytes:
    """CBOR initial-byte head for the given major type and unsigned value."""
    if value < 24:
        return bytes([mt | value])
    if value <= 0xFF:
        return bytes([mt | 24, value])
    if value <= 0xFFFF:
        return bytes([mt | 25]) + struct.pack(">H", value)
    if value <= 0xFFFFFFFF:
        return bytes([mt | 26]) + struct.pack(">I", value)
    return bytes([mt | 27]) + struct.pack(">Q", value)


def encode_uint(v: int) -> bytes:
    return _head(0x00, v)


def encode_text(s: str) -> bytes:
    b = s.encode("utf-8")
    return _head(0x60, len(b)) + b


def encode_bytes(b: bytes) -> bytes:
    return _head(0x40, len(b)) + b


def encode_array(items: List[bytes]) -> bytes:
    return _head(0x80, len(items)) + b"".join(items)


def encode_map(entries: List[Tuple[bytes, bytes]]) -> bytes:
    """Canonical CBOR map: keys sorted by their encoded bytes (RFC 8949 4.2.1)."""
    entries = sorted(entries, key=lambda kv: kv[0])
    return _head(0xA0, len(entries)) + b"".join(k + v for k, v in entries)


def object_encode(fields: Dict[str, bytes]) -> bytes:
    """Encode a dict[str, encoded_value] as a canonical CBOR map."""
    return encode_map([(encode_text(k), v) for k, v in fields.items()])


def check_enum(enum_name: str, value: str) -> int:
    m = ENUM_MAPS.get(enum_name)
    if m is None:
        raise ValueError(f"unknown enum {enum_name!r}")
    if value not in m:
        raise ValueError(f"enum {enum_name} has no mapping for {value!r} (rejected, V-CANON-004)")
    return m[value]


def schema_id_derivation(object_type: str, version: int) -> bytes:
    """schema_id = SHA256( profile || 0x00 || object_type || 0x00 || be32(version) )"""
    h = hashlib.sha256()
    h.update(CANONICAL_ENCODING_PROFILE.encode("utf-8"))
    h.update(b"\x00")
    h.update(object_type.encode("utf-8"))
    h.update(b"\x00")
    h.update(struct.pack(">I", version))
    return h.digest()


def trim0x(s: str) -> str:
    if s.startswith("0x") or s.startswith("0X"):
        return s[2:]
    return s


def hex_to_bytes(s: str) -> bytes:
    return bytes.fromhex(trim0x(s))


def encode_hex32(hex_str: str) -> bytes:
    return encode_bytes(hex_to_bytes(hex_str))


def trust_event_encode(ev: dict) -> bytes:
    """Encode a TrustEvent dict to canonical CBOR bytes.

    Required keys: schema_version, trust_event_id, trust_subject_id, event_type,
    severity, status, evidence_root. Optional keys are encoded only when present
    and non-empty (missing != empty, V-CANON-003).
    """
    sv = ev["schema_version"]
    if sv != 1:
        raise ValueError(f"TrustEvent schema_version {sv} != 1 (rejected, V-CANON-006)")

    for req in ("trust_event_id", "trust_subject_id", "evidence_root"):
        v = ev.get(req)
        if not v:
            raise ValueError(f"TrustEvent missing required field {req}")
        if len(hex_to_bytes(v)) != 32:
            raise ValueError(f"TrustEvent field {req} must be 32 bytes")

    sev = check_enum("severity", ev["severity"])
    status = check_enum("status", ev["status"])

    fields = {
        "evidence_root": encode_hex32(ev["evidence_root"]),
        "event_type": encode_text(ev["event_type"]),
        "schema_version": encode_uint(sv),
        "severity": encode_uint(sev),
        "status": encode_uint(status),
        "trust_event_id": encode_hex32(ev["trust_event_id"]),
        "trust_subject_id": encode_hex32(ev["trust_subject_id"]),
    }

    # optional 32-byte hex fields
    for key in ("related_subject_root", "relationship_scope_hash", "source_operation_id",
                "source_settlement_id", "source_dispute_id", "approval_root"):
        v = ev.get(key)
        if not v:
            continue
        if len(hex_to_bytes(v)) != 32:
            raise ValueError(f"TrustEvent optional field {key} must be 32 bytes")
        fields[key] = encode_hex32(v)

    conf = ev.get("confidence")
    if conf:
        fields["confidence"] = encode_uint(check_enum("confidence", conf))
    if ev.get("occurred_at") is not None:
        fields["occurred_at"] = encode_uint(int(ev["occurred_at"]))
    if ev.get("effective_block") is not None:
        fields["effective_block"] = encode_uint(int(ev["effective_block"]))

    return object_encode(fields)


def trust_event_envelope_params(schema_version: int = 1):
    if schema_version != 1:
        raise ValueError("TrustEvent schema_version must be 1")
    return {
        "domain": b"AEGIS:TRUST:EVENT:v1",
        "schema_id": schema_id_derivation("TrustEvent", schema_version),
        "schema_version": schema_version,
        "algorithm_id": CANONICAL_ALGO_SHA256,
    }


def envelope_preimage(params: dict, payload: bytes) -> bytes:
    """H( domain || schema_id || schema_version || algorithm_id || length || bytes )"""
    out = bytearray()
    out += params["domain"]
    out += params["schema_id"]
    out += struct.pack(">Q", params["schema_version"])
    out += struct.pack(">Q", params["algorithm_id"])
    out += struct.pack(">Q", len(payload))
    out += payload
    return bytes(out)


def trust_event_hash(ev: dict) -> Tuple[str, bytes, bytes]:
    payload = trust_event_encode(ev)
    params = trust_event_envelope_params(ev["schema_version"])
    pre = envelope_preimage(params, payload)
    digest = hashlib.sha256(pre).hexdigest()
    return "0x" + digest, payload, pre