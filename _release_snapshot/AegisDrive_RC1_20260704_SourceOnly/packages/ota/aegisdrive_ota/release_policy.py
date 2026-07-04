from aegisdrive_core.hash_utils import stable_json_hash

def evaluate_release(release: dict, current_version: str | None = None) -> dict:
    reason = "ota verification passed"
    decision = "ALLOW"
    if release.get("revoked"):
        reason = "release revoked"
        decision = "DENY"
    elif current_version and release.get("version") and release["version"] < current_version:
        reason = "rollback detected"
        decision = "DENY"
    return {"decision": decision, "reason": reason, "manifest_hash": stable_json_hash(release)}
