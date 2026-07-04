from aegisdrive_signalfabric import CANDecoder


def adapt(can_id: str, payload: str) -> dict:
    return CANDecoder().decode(can_id, payload)
