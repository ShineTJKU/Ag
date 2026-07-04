import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
for extra in [
    ROOT / "packages" / "core",
    ROOT / "packages" / "vehicle-twin",
]:
    text = str(extra)
    if text not in sys.path:
        sys.path.insert(0, text)

import uvicorn
from fastapi import FastAPI

from app.api.vehicle_twin import build_router
from app.config import load_settings
from aegisdrive_vehicle_twin import VehicleRuntime, FleetCampaignStore, OTAUpdateAgent
from aegisdrive_vehicle_twin.ota_update_agent import HttpGatewayDecisionClient

settings = load_settings()
campaign_store = FleetCampaignStore()
runtime = VehicleRuntime(campaign_store)
gateway_client = HttpGatewayDecisionClient(settings.gateway_url)
agent = OTAUpdateAgent(runtime, campaign_store, gateway_client)

app = FastAPI(title="AegisDrive Vehicle Digital Twin")
app.include_router(build_router(runtime, agent))


@app.get("/health")
def health():
    return {"status": "ok", "service": "vehicle-digital-twin", "gateway_boundary": "enforced"}


if __name__ == "__main__":
    uvicorn.run(app, host=settings.host, port=settings.port)
