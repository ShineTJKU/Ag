from aegisdrive_digital_key.signature_verifier import verify_signature

def evaluate_unlock(grant: dict | None, nonce_seen: bool, signature: str) -> dict:
    if nonce_seen:
        return {"decision": "DENY", "reason": "replay_detected", "code": "DIGITAL_KEY_REPLAY_DETECTED"}
    if not verify_signature(signature):
        return {"decision": "DENY", "reason": "invalid key signature", "code": "DIGITAL_KEY_INVALID_SIGNATURE"}
    if not grant or grant.get("revoked"):
        return {"decision": "DENY", "reason": "authorization denied", "code": "AUTHORIZATION_DENIED"}
    return {"decision": "ALLOW", "reason": "digital key verified", "code": "OK"}
