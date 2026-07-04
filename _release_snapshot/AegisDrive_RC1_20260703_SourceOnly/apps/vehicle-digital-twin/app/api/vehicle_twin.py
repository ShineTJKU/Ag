from fastapi import APIRouter


def build_router(runtime, agent):
    router = APIRouter(tags=["vehicle-twin"])

    @router.get("/api/v1/vehicle-twin/status")
    def get_status():
        return runtime.get_status()

    @router.get("/api/v1/vehicle-twin/vehicles")
    def list_vehicles():
        return {"status": "ok", "vehicles": runtime.list_vehicles()}

    @router.get("/api/v1/vehicle-twin/vehicles/{vehicle_id}")
    def get_vehicle(vehicle_id: str):
        vehicle = runtime.get_vehicle(vehicle_id)
        return {"status": "ok", "vehicle": vehicle} if vehicle else {"status": "not_found", "vehicle_id": vehicle_id}

    @router.post("/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/check-campaign")
    def check_campaign(vehicle_id: str):
        return agent.check_campaign(vehicle_id)

    @router.post("/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/download")
    def download(vehicle_id: str, payload: dict):
        campaign_id = payload["campaign_id"]
        manifest = agent.download_manifest(vehicle_id, campaign_id)
        chunks = agent.download_chunks(vehicle_id, campaign_id)
        return {"status": "chunks_downloaded", "manifest": manifest, "chunks": chunks}

    @router.post("/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/install")
    def install(vehicle_id: str, payload: dict):
        return agent.install(vehicle_id, payload["campaign_id"])

    @router.post("/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/activate")
    def activate(vehicle_id: str, payload: dict):
        return agent.activate(vehicle_id, payload["ecu_id"], payload.get("boot_success", True))

    @router.post("/api/v1/vehicle-twin/vehicles/{vehicle_id}/ota/report")
    def report(vehicle_id: str, payload: dict):
        return agent.report(vehicle_id, payload["campaign_id"], payload["ecu_id"])

    @router.get("/api/v1/vehicle-twin/vehicles/{vehicle_id}/ecus")
    def list_ecus(vehicle_id: str):
        return {"status": "ok", "vehicle_id": vehicle_id, "ecus": runtime.get_ecus(vehicle_id)}

    @router.get("/api/v1/vehicle-twin/vehicles/{vehicle_id}/ecus/{ecu_id}")
    def get_ecu(vehicle_id: str, ecu_id: str):
        ecu = runtime.get_ecu(vehicle_id, ecu_id)
        return ecu if ecu else {"status": "not_found", "vehicle_id": vehicle_id, "ecu_id": ecu_id}

    @router.post("/api/v1/vehicle-twin/vehicles/{vehicle_id}/ecus/{ecu_id}/rollback")
    def rollback(vehicle_id: str, ecu_id: str):
        return runtime.ecu_simulator.rollback(ecu_id)

    return router
