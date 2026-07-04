def is_authorized(grant: dict | None) -> bool:
    return bool(grant) and not grant.get("revoked", False)
