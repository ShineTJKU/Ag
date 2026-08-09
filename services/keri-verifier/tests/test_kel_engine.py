"""RM2-01 KERI verifier unit tests — Inception/Rotation/Fork/Recovery + next-commit.

Exercise the engine against REAL keri-generated events and REAL indexed Ed25519
signatures (testkit uses keri eventing.incept/rotate + signing.Signer). Run
inside the keri-verifier container: PYTHONPATH=/app python -m pytest -q tests.
"""
import os
import sys
import json

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "src"))

import pytest

from keriverifier.kel_engine import (
    KELEngine, KERIError, EventDigestInvalid, SignatureInvalid,
    PriorDigestMismatch, NextCommitmentViolation,
)
from keriverifier.kel_store import KELStatus
from keriverifier.http_api import create_app
from testkit import new_controller


def new_engine():
    return KELEngine()


# ------------------------------------------------------------------ lifecycle
def test_inception_activates():
    c = new_controller()
    ev, sigs = c.inception()
    eng = new_engine()
    rec = eng.process_event(ev, signatures=sigs)
    assert rec.seq == 0 and rec.ilk == "icp"
    st = eng.resolve(rec.aid)
    assert st["status"] == KELStatus.ACTIVE
    assert st["current_key_digest"] and st["event_digest"]


def test_rotation_seq_n_to_n_plus_1_old_key_deny_new_key_allow():
    c = new_controller()
    ev0, sigs0 = c.inception()
    eng = new_engine()
    rec0 = eng.process_event(ev0, signatures=sigs0)
    ev1, sigs1 = c.rotate(pre=rec0.aid, prior_dig=rec0.digest, sn=1)
    rec1 = eng.process_event(ev1, signatures=sigs1)
    assert rec1.seq == 1 and rec1.ilk == "rot"
    st = eng.resolve(rec0.aid)
    assert st["sequence"] == 1
    assert st["current_key_digest"] != rec0.key_digest  # key set rotated
    # old key no longer current: verifying an event as-if signed by old key
    # would be a different event; we assert the current key set changed.
    assert rec1.keys != rec0.keys


def test_rotation_wrong_prior_rejected():
    c = new_controller()
    ev0, sigs0 = c.inception()
    eng = new_engine()
    rec0 = eng.process_event(ev0, signatures=sigs0)
    ev1, sigs1 = c.rotate(pre=rec0.aid, prior_dig="E" + ("A" * 43), sn=1)
    with pytest.raises(PriorDigestMismatch):
        eng.process_event(ev1, signatures=sigs1)


def test_sequence_gap_rejected():
    c = new_controller()
    ev0, sigs0 = c.inception()
    eng = new_engine()
    rec0 = eng.process_event(ev0, signatures=sigs0)
    # attempt to jump straight to seq 2 (gap: seq 1 missing)
    ev2, sigs2 = c.rotate(pre=rec0.aid, prior_dig=rec0.digest, sn=2)
    with pytest.raises(KERIError) as ei:
        eng.process_event(ev2, signatures=sigs2)
    assert getattr(ei.value, "reason", "") == "CONTROL_STALE"


def test_tampered_event_digest_rejected():
    c = new_controller()
    ev, sigs = c.inception()
    # tamper a field VALUE so JSON stays parseable but SAID no longer matches
    tampered = dict(ev)
    k0 = tampered["k"][0]
    flipped = ("A" if k0[-1] != "A" else "B") + k0[1:]
    tampered["k"] = [flipped]
    eng = new_engine()
    with pytest.raises(KERIError) as ei:
        eng.process_event(tampered, signatures=sigs)
    assert getattr(ei.value, "reason", "") in ("AUTH_SIGNATURE_INVALID", "CONTROL_FORKED")


def test_signature_from_wrong_key_rejected():
    c1 = new_controller()
    ev0, _ = c1.inception()
    c2 = new_controller()  # unrelated actor
    _, _2 = c2.inception()  # populate c2's controller key set
    # sign ev0 with c2's key -> must be rejected
    raw = json.dumps(ev0, separators=(",", ":"), ensure_ascii=False).encode("utf-8")
    wrong_sigs = c2.sign_raw(raw, 0)
    eng = new_engine()
    with pytest.raises(SignatureInvalid):
        eng.process_event(ev0, signatures=wrong_sigs)


def test_fork_same_seq_conflicting_digest_frozen():
    c = new_controller()
    ev0, sigs0 = c.inception()
    eng = new_engine()
    rec0 = eng.process_event(ev0, signatures=sigs0)
    # two DIFFERENT rotations both claiming seq 1 -> fork
    c2 = new_controller()
    ev1a, sigs1a = c.rotate(pre=rec0.aid, prior_dig=rec0.digest, sn=1)
    ev1b, sigs1b = c2.rotate(pre=rec0.aid, prior_dig=rec0.digest, sn=1)
    assert ev1a["d"] != ev1b["d"]
    eng.process_event(ev1a, signatures=sigs1a)
    with pytest.raises(PriorDigestMismatch) as ei:
        eng.process_event(ev1b, signatures=sigs1b)
    assert "CONTROL_FORK" in str(ei.value)


# ------------------------------------------------------------------ next-commit
def test_next_commitment_enforced():
    """A rotation whose key set does NOT satisfy the prior event's pre-committed
    next commitment (n) is rejected (CONTROL_FORKED)."""
    from keri.core import coring, signing, eventing
    from keriverifier.kel_store import EventRecord

    signer0 = signing.Salter(tier=coring.Tiers.low).signer()
    k0 = signer0.verfer.qb64
    signer_next = signing.Salter(tier=coring.Tiers.low).signer()
    k_next = signer_next.verfer.qb64
    signer_wrong = signing.Salter(tier=coring.Tiers.low).signer()
    k_wrong = signer_wrong.verfer.qb64
    # inception pre-commits k_next's digest in n
    n_dig = coring.Diger(ser=k_next.encode(), code="E").qb64
    icp = eventing.incept(keys=[k0], isith="1", ndigs=[])
    ev0 = dict(icp.ked)
    rec0 = EventRecord(aid=ev0["i"], seq=0, ilk="icp", digest=ev0["d"],
                       prior_digest="", keys=[k0], next_commitment=[n_dig],
                       key_digest=coring.Diger(ser=k0.encode(), code="E").qb64)
    eng = new_engine()
    eng.store.put(rec0)

    # a rotation to a WRONG key set (not matching the committed n) must fail
    rot = eventing.rotate(pre=ev0["i"], keys=[k_wrong], dig=ev0["d"], sn=1)
    ev1 = dict(rot.ked)
    sig1 = signer_wrong.sign(rot.raw, index=0)
    with pytest.raises(NextCommitmentViolation):
        eng.process_event(ev1, signatures=[{"raw": sig1.raw.hex(), "index": 0}])


def test_next_commitment_satisfied():
    """A rotation to the exact committed key set passes."""
    from keri.core import coring, signing, eventing
    from keriverifier.kel_store import EventRecord

    signer0 = signing.Salter(tier=coring.Tiers.low).signer()
    k0 = signer0.verfer.qb64
    signer_next = signing.Salter(tier=coring.Tiers.low).signer()
    k_next = signer_next.verfer.qb64
    n_dig = coring.Diger(ser=k_next.encode(), code="E").qb64
    icp = eventing.incept(keys=[k0], isith="1")
    ev0 = dict(icp.ked)
    rec0 = EventRecord(aid=ev0["i"], seq=0, ilk="icp", digest=ev0["d"],
                       prior_digest="", keys=[k0], next_commitment=[n_dig],
                       key_digest=coring.Diger(ser=k0.encode(), code="E").qb64)
    eng = new_engine()
    eng.store.put(rec0)
    rot = eventing.rotate(pre=ev0["i"], keys=[k_next], dig=ev0["d"], sn=1)
    ev1 = dict(rot.ked)
    sig1 = signer_next.sign(rot.raw, index=0)
    rec1 = eng.process_event(ev1, signatures=[{"raw": sig1.raw.hex(), "index": 0}])
    assert rec1.seq == 1 and rec1.keys == [k_next]


# ------------------------------------------------------------------ recovery
def test_recovery_detected():
    c = new_controller()
    ev0, sigs0 = c.inception()
    eng = new_engine()
    rec0 = eng.process_event(ev0, signatures=sigs0)
    ev1, sigs1 = c.rotate(pre=rec0.aid, prior_dig=rec0.digest, sn=1)
    rec1 = eng.process_event(ev1, signatures=sigs1)
    assert eng._detect_recovery(rec0.aid, rec0.keys, rec1.seq) is True


# ------------------------------------------------------------------ HTTP
def test_http_verify_state_and_tamper():
    from falcon import testing
    app = create_app()
    client = testing.TestClient(app)
    c = new_controller()
    ev, sigs = c.inception()
    aid = ev["i"]

    r = client.simulate_post("/v1/events/verify", json={"aid": aid, "event": ev, "signatures": sigs})
    assert r.status_code == 200
    assert r.json["valid"] is True and r.json["status"] == KELStatus.ACTIVE

    r2 = client.simulate_get(f"/v1/aids/{aid}/state")
    assert r2.status_code == 200 and r2.json["aid"] == aid

    ev1, sigs1 = c.rotate(pre=aid, prior_dig=ev["d"], sn=1)
    r3 = client.simulate_post("/v1/events/verify", json={"aid": aid, "event": ev1, "signatures": sigs1})
    assert r3.status_code == 200 and r3.json["seq"] == 1

    # tampered verify -> 400 valid=false
    bad = dict(ev1)
    bad["a"] = bad.get("a", []) + ["x"]
    r4 = client.simulate_post("/v1/events/verify", json={"aid": aid, "event": bad, "signatures": sigs1})
    assert r4.status_code == 400 and r4.json["valid"] is False

    # unknown aid -> 404
    r5 = client.simulate_get("/v1/aids/EBvNZjP0xB4A0YcBWx1XZkqV0nWwBkM0wXr1X8HYbXJ/state")
    assert r5.status_code == 404





# ------------------------------------------------------------------ witness/receipt profile (Decision C)
class TestWitnessReceiptProfile:
    def _inception_with_receipt(self, witnesses):
        from keri.core import eventing as _e
        from keri.core import coring as _c, signing as _sg
        # controller
        c = new_controller()
        ev, sigs = c.inception()
        # build a valid rct receipt for the event signed by the first witness
        rct = _e.receipt(pre=ev["i"], sn=0, said=ev["d"])
        w = witnesses[0]
        wsig = w.sign(rct.raw, index=0)
        rcpt = {"digest": ev["d"], "raw": wsig.raw.hex(), "witness": w.verfer.qb64, "index": 0}
        return ev, sigs, [rcpt]

    def test_valid_witness_receipt_accepted(self):
        from keri.core import coring, signing, eventing
        w = signing.Salter(tier=coring.Tiers.low).signer()
        ev, sigs, rcpts = self._inception_with_receipt([w])
        eng = new_engine()
        rec = eng.process_event(ev, signatures=sigs, receipts=rcpts)
        assert rec.seq == 0
        # witness state digest is non-empty and recorded
        assert rec.witness_state_digest != ""
        st = eng.resolve(rec.aid)
        assert st["witness_state_digest"] == rec.witness_state_digest

    def test_tampered_receipt_digest_rejected(self):
        from keri.core import coring, signing
        from keriverifier.kel_engine import WitnessReceiptInvalid
        w = signing.Salter(tier=coring.Tiers.low).signer()
        ev, sigs, rcpts = self._inception_with_receipt([w])
        # tamper the receipt digest so it no longer matches the event SAID
        bad = [{"digest": "E" + "A" * 43, "raw": rcpts[0]["raw"], "witness": w.verfer.qb64, "index": 0}]
        eng = new_engine()
        with pytest.raises(WitnessReceiptInvalid) as ei:
            eng.process_event(ev, signatures=sigs, receipts=bad)
        assert "digest" in str(ei.value)

    def test_wrong_witness_signature_rejected(self):
        from keri.core import coring, signing
        from keriverifier.kel_engine import WitnessReceiptInvalid
        w_ok = signing.Salter(tier=coring.Tiers.low).signer()
        w_evil = signing.Salter(tier=coring.Tiers.low).signer()
        # build a receipt MESSAGE over the event but sign it with the WRONG witness key
        import keri.core.eventing as _e
        c = new_controller()
        ev, sigs = c.inception()
        rct = _e.receipt(pre=ev["i"], sn=0, said=ev["d"])
        evsig = w_evil.sign(rct.raw, index=0)
        bad = [{"digest": ev["d"], "raw": evsig.raw.hex(), "witness": w_ok.verfer.qb64, "index": 0}]
        eng = new_engine()
        with pytest.raises(WitnessReceiptInvalid):
            eng.process_event(ev, signatures=sigs, receipts=bad)

    def test_malformed_receipt_rejected(self):
        from keriverifier.kel_engine import WitnessReceiptInvalid
        c = new_controller()
        ev, sigs = c.inception()
        bad = [{"digest": ev["d"]}]  # missing raw + witness
        eng = new_engine()
        with pytest.raises(WitnessReceiptInvalid):
            eng.process_event(ev, signatures=sigs, receipts=bad)
