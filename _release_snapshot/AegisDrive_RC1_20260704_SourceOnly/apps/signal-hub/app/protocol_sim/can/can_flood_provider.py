def flood_frames(can_id: str, count: int = 10) -> list[dict]:
    return [{"can_id": can_id, "payload": "000000FF", "sequence": index} for index in range(count)]
