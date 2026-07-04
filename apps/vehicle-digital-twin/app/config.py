from dataclasses import dataclass
from pathlib import Path
import os
import json


@dataclass
class Settings:
    root_dir: Path
    host: str
    port: int
    gateway_url: str


def load_settings() -> Settings:
    root = Path(__file__).resolve().parents[2]
    deployment_path = root / "configs" / "deployment" / f"{os.getenv('AEGIS_PROFILE', 'local')}.json"
    deployment = json.loads(deployment_path.read_text(encoding="utf-8")) if deployment_path.exists() else {}
    return Settings(
        root_dir=root,
        host=os.getenv("AEGIS_VEHICLE_TWIN_HOST", "0.0.0.0"),
        port=int(os.getenv("AEGIS_VEHICLE_TWIN_PORT", 8400)),
        gateway_url=os.getenv("AEGIS_GATEWAY_URL") or deployment.get("gateway_url", ""),
    )
