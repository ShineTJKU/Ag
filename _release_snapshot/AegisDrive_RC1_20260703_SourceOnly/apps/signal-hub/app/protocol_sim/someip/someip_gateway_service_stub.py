from aegisdrive_signalfabric import SOMEIPEventStub


def emit_demo_event():
    return SOMEIPEventStub().to_gateway_event("0x1234", "0x1001", {"event": "demo"})
