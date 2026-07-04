import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
for extra in [
    ROOT / "packages" / "core",
    ROOT / "packages" / "signalfabric",
]:
    text = str(extra)
    if text not in sys.path:
        sys.path.insert(0, text)

import uvicorn
from fastapi import FastAPI
from app.config import load_settings
from app.api.signals import build_router
from aegisdrive_signalfabric import VSSCatalog, SignalSnapshotStore, VSSValidator, CSVReplayEngine, CANDecoder, SOMEIPEventStub
import requests

settings = load_settings()
settings.runtime_dir.mkdir(parents=True, exist_ok=True)
catalog = VSSCatalog()
store = SignalSnapshotStore()
validator = VSSValidator(catalog)
replay_engine = CSVReplayEngine(store)
can_decoder = CANDecoder()
someip_stub = SOMEIPEventStub()

def gateway_evaluate(snapshot: dict, source: str) -> dict:
    payload = {
        "request_id": "req-signal-hub-001",
        "trace_id": "trace-signal-hub-001",
        "vehicle_id": "VEHICLE_001",
        "gateway_id": "GATEWAY_001",
        "input_source": source,
        "input_protocol": "VSS_SNAPSHOT",
        "signals": [
            {
                "path": path,
                "value": data["value"],
                "timestamp": data["timestamp"],
                "source": data["source"],
            }
            for path, data in snapshot.get("signals", {}).items()
        ],
    }
    try:
        response = requests.post(settings.gateway_url.rstrip("/") + "/api/v1/gateway/signals/evaluate", json=payload, timeout=5)
        response.raise_for_status()
        return response.json()
    except Exception as exc:
        return {"service": "signal-hub", "status": "gateway_unavailable", "failure_reason": str(exc)}
app = FastAPI(title="AegisDrive Signal Hub")
app.include_router(build_router(catalog, store, validator, replay_engine, can_decoder, someip_stub, ROOT, gateway_evaluate))

@app.get("/health")
def health():
    return {"success": True, "data": {"service": "signal-hub", "healthy": True, "maturity": "IMPLEMENTED", "capability": "SignalFabric"}}

if __name__ == "__main__":
    uvicorn.run(app, host=settings.host, port=settings.port)
