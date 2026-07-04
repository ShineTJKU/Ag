from __future__ import annotations


class CANDecoder:
    def __init__(self):
        self.mapping = {
            "0x101": ("Vehicle.Speed", lambda payload: int(payload, 16) / 10),
            "0x102": ("Vehicle.Body.Doors.FrontLeft.IsOpen", lambda payload: payload.endswith("01")),
            "0x103": ("Vehicle.ADAS.Warning.RoadHazard", lambda payload: "high" if payload.endswith("FF") else "none"),
        }

    def decode(self, can_id: str, payload: str) -> dict:
        entry = self.mapping.get(can_id)
        if not entry:
            return {"status": "unknown_can_id", "can_id": can_id}
        path, decoder = entry
        return {"status": "decoded", "path": path, "value": decoder(payload)}
