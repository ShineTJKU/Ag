from aegisdrive_signalfabric import SOMEIPEventStub


def adapt(payload: dict) -> dict:
    return SOMEIPEventStub().to_gateway_event("0x1234", "0x1001", payload)
