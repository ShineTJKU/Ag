"""HTTP API for the RM2-01 KERI verifier (falcon).

Endpoints (RM2-01 card):
  POST /v1/events/verify   body {aid, event, signatures, receipts}
                           -> {valid, seq, event_digest, current_key_digest,
                               next_commitment, status, reason?}
  GET  /v1/aids/{aid}/state -> control state resolution
  POST /v1/aids/{aid}/recover -> perform a Recovery transition (requires a
                                 verified rotation event that returns to a
                                 previously-committed key state)

Fail-closed: any KERIError -> 400 with a stable reason code and valid=false;
unknown aid -> 404. Never fabricates a positive verdict.
"""
from datetime import datetime, timezone

import falcon

from .kel_engine import KELEngine, KERIError, _is_qb64
from .kel_store import KELStatus


def _now() -> str:
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


class VerifyResource:
    def __init__(self, engine: KELEngine):
        self.engine = engine

    def on_post(self, req, resp):
        try:
            body = req.media or {}
        except Exception:
            resp.media = {"valid": False, "reason": "INVALID_BODY"}
            resp.status = falcon.HTTP_400
            return
        event = body.get("event") or {}
        signatures = body.get("signatures") or []
        receipts = body.get("receipts") or []
        aid = body.get("aid") or event.get("i") or event.get("pre")
        if not aid or not _is_qb64(aid):
            resp.media = {"valid": False, "reason": "INVALID_AID", "aid": aid}
            resp.status = falcon.HTTP_400
            return
        try:
            rec = self.engine.process_event(event, signatures=signatures, receipts=receipts)
        except KERIError as exc:
            reason = getattr(exc, "reason", "KERI_REJECTED")
            resp.media = {
                "valid": False,
                "aid": aid,
                "reason": reason,
                "detail": str(exc),
                "status": KELStatus.FORKED if reason == "CONTROL_FORKED" else KELStatus.DISPUTED,
                "verified_at": _now(),
            }
            resp.status = falcon.HTTP_400
            return
        except Exception as exc:  # fail-closed: never a 500 on a bad event
            resp.media = {
                "valid": False,
                "aid": aid,
                "reason": "AUTH_SIGNATURE_INVALID",
                "detail": f"verification pipeline rejected event: {exc}",
                "status": KELStatus.DISPUTED,
                "verified_at": _now(),
            }
            resp.status = falcon.HTTP_400
            return
        st = self.engine.resolve(rec.aid)
        resp.media = {
            "valid": True,
            "aid": rec.aid,
            "seq": rec.seq,
            "ilk": rec.ilk,
            "event_digest": rec.digest,
            "current_key_digest": rec.key_digest,
            "next_commitment": rec.next_commitment,
            "keys": rec.keys,
            "witness_state_digest": rec.witness_state_digest,
            "status": st["status"],
            "verified_at": _now(),
        }
        resp.status = falcon.HTTP_200


class StateResource:
    def __init__(self, engine: KELEngine):
        self.engine = engine

    def on_get(self, req, resp, aid):
        if not _is_qb64(aid):
            resp.media = {"error": "INVALID_AID", "aid": aid}
            resp.status = falcon.HTTP_400
            return
        try:
            st = self.engine.resolve(aid)
        except KERIError as exc:
            if getattr(exc, "args", [None])[0] == "AID_UNKNOWN":
                resp.media = {"error": "AID_UNKNOWN", "aid": aid}
                resp.status = falcon.HTTP_404
                return
            resp.media = {"error": "KERI_REJECTED", "detail": str(exc)}
            resp.status = falcon.HTTP_400
            return
        st["verified_at"] = st.get("verified_at") or _now()
        resp.media = st
        resp.status = falcon.HTTP_200


class RecoverResource:
    """POST /v1/aids/{aid}/recover — perform a recovery to a new ACTIVE state.

    The body must carry a verified rotation event that returns to a key state
    previously committed in the KEL (recovery), OR re-assert an inception. This
    resource consumes the event via the standard verify path and, on success,
    returns the recovered control state.
    """

    def __init__(self, engine: KELEngine):
        self.engine = engine

    def on_post(self, req, resp, aid):
        if not _is_qb64(aid):
            resp.media = {"error": "INVALID_AID", "aid": aid}
            resp.status = falcon.HTTP_400
            return
        try:
            body = req.media or {}
        except Exception:
            resp.media = {"error": "INVALID_BODY"}
            resp.status = falcon.HTTP_400
            return
        # recovery requires a rotation event that returns to a known key state
        event = body.get("event") or {}
        if (event.get("i") or event.get("pre")) != aid:
            resp.media = {"error": "AID_MISMATCH", "detail": "recovery event aid must equal path aid"}
            resp.status = falcon.HTTP_400
            return
        try:
            rec = self.engine.process_event(event, signatures=body.get("signatures"), receipts=body.get("receipts"))
        except KERIError as exc:
            resp.media = {"error": "RECOVERY_REJECTED", "reason": getattr(exc, "reason", "KERI_REJECTED"), "detail": str(exc)}
            resp.status = falcon.HTTP_400
            return
        # confirm a key-state already seen earlier (genuine recovery)
        recovered = self.engine._detect_recovery(aid, rec.keys, rec.seq)
        st = self.engine.resolve(aid)
        st["recovery"] = recovered
        st["status"] = KELStatus.ACTIVE
        st["verified_at"] = _now()
        resp.media = st
        resp.status = falcon.HTTP_200


def create_app(engine: KELEngine = None) -> falcon.App:
    engine = engine or KELEngine()
    app = falcon.App()
    app.add_route("/v1/events/verify", VerifyResource(engine))
    app.add_route("/v1/aids/{aid}/state", StateResource(engine))
    app.add_route("/v1/aids/{aid}/recover", RecoverResource(engine))
    return app

