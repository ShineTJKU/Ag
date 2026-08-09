"""KEL store — append-only log of verified KERI events per AID.

The KEL is the authoritative record of control events for an identifier.
The verifier keeps an in-process append-only KEL (keyed by (aid, seq)); the
Go side persists the derived control_state / control_event rows to MySQL
(apps/cloud-api-go up80). Chain membership: (aid, seq) -> digest is
single-valued; a second event claiming the same (aid, seq) with a different
digest is a CONTROL_FORK (surfaced by the engine, never overwritten).

This module only stores and indexes; ALL verification semantics live in
kel_engine.py on top of keri's coring/signing/eventing primitives.
"""
from __future__ import annotations

import threading
from typing import Dict, List, Optional, Tuple


class KELStatus:
    """Mirror of control_state.status (RM2-D2 §9)."""
    ACTIVE = "ACTIVE"
    ROTATING = "ROTATING"
    DISPUTED = "DISPUTED"
    FORKED = "FORKED"
    RECOVERY_REQUIRED = "RECOVERY_REQUIRED"
    REVOKED = "REVOKED"
    CLOSED = "CLOSED"


class EventRecord:
    __slots__ = ("aid", "seq", "ilk", "digest", "prior_digest", "keys", "next_commitment",
                 "key_digest", "signatures", "receipts", "witness_state_digest", "verified")
    
    def __init__(self, aid, seq, ilk, digest, prior_digest, keys, next_commitment,
                 key_digest, signatures=None, receipts=None, witness_state_digest="", verified=True):
        self.aid = aid
        self.seq = int(seq)
        self.ilk = ilk
        self.digest = digest
        self.prior_digest = prior_digest
        self.keys = list(keys or [])
        self.next_commitment = next_commitment
        self.key_digest = key_digest
        self.signatures = list(signatures or [])
        self.receipts = list(receipts or [])
        self.witness_state_digest = witness_state_digest or ""
        self.verified = bool(verified)

    def to_dict(self) -> dict:
        return {
            "aid": self.aid, "seq": self.seq, "ilk": self.ilk,
            "digest": self.digest, "prior_digest": self.prior_digest,
            "keys": self.keys, "next_commitment": self.next_commitment,
            "key_digest": self.key_digest, "signatures": self.signatures,
            "receipts": self.receipts, "witness_state_digest": self.witness_state_digest,
            "verified": self.verified,
        }

    @classmethod
    def from_dict(cls, d: dict) -> "EventRecord":
        return cls(d["aid"], d["seq"], d["ilk"], d["digest"], d.get("prior_digest", ""),
                   d.get("keys", []), d.get("next_commitment", []),
                   d.get("key_digest", ""), d.get("signatures", []),
                   d.get("receipts", []), d.get("witness_state_digest", ""),
                   d.get("verified", True))


class KELStore:
    """Append-only, thread-safe KEL. Inception(seq 0) must establish the AID."""

    def __init__(self):
        self._lock = threading.RLock()
        # aid -> {seq:int -> EventRecord}
        self._events: Dict[str, Dict[int, EventRecord]] = {}

    # ---- write ----
    def put(self, rec: EventRecord) -> Optional[EventRecord]:
        """Append a verified event. Returns the prior conflicting record if the
        same (aid, seq) is claimed with a different digest (CONTROL_FORK),
        else None. Terminates the conflict (fork) without corruption."""
        with self._lock:
            chain = self._events.setdefault(rec.aid, {})
            existing = chain.get(rec.seq)
            if existing is not None:
                if existing.digest != rec.digest:
                    # same (aid, seq), conflicting digest -> fork
                    return existing
                return None  # idempotent replay of the exact same event
            chain[rec.seq] = rec
            return None

    # ---- read ----
    def get(self, aid: str, seq: int) -> Optional[EventRecord]:
        with self._lock:
            return self._events.get(aid, {}).get(seq)

    def chain(self, aid: str) -> List[EventRecord]:
        """KEL for an AID, ordered ascending by seq."""
        with self._lock:
            recs = list(self._events.get(aid, {}).values())
        recs.sort(key=lambda r: r.seq)
        return recs

    def latest_seq(self, aid: str) -> Optional[int]:
        recs = self.chain(aid)
        return recs[-1].seq if recs else None

    def latest(self, aid: str) -> Optional[EventRecord]:
        recs = self.chain(aid)
        return recs[-1] if recs else None

    def has(self, aid: str) -> bool:
        with self._lock:
            return aid in self._events

    def snapshot(self) -> dict:
        """JSON-serializable snapshot for evidence/restart."""
        with self._lock:
            return {aid: {str(seq): r.to_dict() for seq, r in chain.items()}
                    for aid, chain in self._events.items()}
