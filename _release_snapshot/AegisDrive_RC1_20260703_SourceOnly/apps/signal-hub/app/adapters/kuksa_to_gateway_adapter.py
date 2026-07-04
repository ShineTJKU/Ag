from aegisdrive_signalfabric import map_snapshot_to_gateway_context


def adapt(snapshot: dict) -> dict:
    return map_snapshot_to_gateway_context(snapshot)
