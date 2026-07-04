from pathlib import Path

from fastapi import APIRouter


def build_router(catalog, store, validator, replay_engine, can_decoder, someip_stub, root: Path, gateway_evaluate):
    router = APIRouter(tags=["signals"])

    @router.get("/api/v1/signals")
    def list_signals():
        return {"success": True, "data": store.latest()}

    @router.get("/api/v1/signals/catalog")
    def get_catalog():
        return {"success": True, "data": {"signals": catalog.as_dict()}}

    @router.get("/api/v1/signals/snapshot/latest")
    def get_latest_snapshot():
        return {"success": True, "data": store.latest()}

    @router.post("/api/v1/signals/update")
    def update_signals(payload: dict):
        updates = payload.get("updates", [])
        errors = []
        valid_updates = []
        for item in updates:
            item_errors = validator.validate_signal(item["path"], item["value"])
            if item_errors:
                errors.append({"path": item["path"], "errors": item_errors})
            else:
                valid_updates.append(item)
        data = store.bulk_update(valid_updates, source=payload.get("source", "api")) if valid_updates else {"applied": [], "snapshot": store.latest()}
        gateway_result = gateway_evaluate(data["snapshot"], payload.get("source", "api"))
        return {"success": True, "data": {"applied": data["applied"], "snapshot": data["snapshot"], "validation_errors": errors, "gateway_result": gateway_result}}

    @router.post("/api/v1/signals/replay/csv")
    def replay_csv(payload: dict):
        csv_path = Path(payload.get("csv_path") or root / "apps" / "signal-hub" / "app" / "kuksa" / "csv" / "normal_drive.csv")
        result = replay_engine.replay(csv_path)
        result["gateway_result"] = gateway_evaluate(result["snapshot"], "csv_replay")
        return {"success": True, "data": result}

    @router.post("/api/v1/signals/replay/stop")
    def stop_replay():
        return {"success": True, "data": replay_engine.stop()}

    @router.get("/api/v1/signals/adapters/status")
    def get_adapter_status():
        return {
            "success": True,
            "data": {
                "local_vss_store": "IMPLEMENTED",
                "csv_replay": "IMPLEMENTED",
                "kuksa": "PARTIAL",
                "can_vcan": "PARTIAL",
                "someip": "PLANNED",
                "can_decoder_known_ids": list(can_decoder.mapping.keys()),
                "someip_stub_transport": someip_stub.to_gateway_event("0x1234", "0x1001", {})["transport"],
            },
        }

    return router
