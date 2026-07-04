def recover_pending(queue: list[dict]) -> dict:
    return {"recovered_count": len(queue), "items": queue}
