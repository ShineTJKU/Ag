from dataclasses import dataclass
from pathlib import Path
import os
import json

@dataclass
class Settings:
    root_dir: Path
    host: str
    port: int
    runtime_dir: Path
    gateway_url: str

def load_settings() -> Settings:
    root = Path(__file__).resolve().parents[3]
    deployment_path = root / "configs" / "deployment" / f"{os.getenv('AEGIS_PROFILE', 'local')}.json"
    deployment = json.loads(deployment_path.read_text(encoding="utf-8")) if deployment_path.exists() else {}
    return Settings(
        root,
        os.getenv("AEGIS_SIGNAL_HUB_HOST", "0.0.0.0"),
        int(os.getenv("AEGIS_SIGNAL_HUB_PORT", 8300)),
        root / os.getenv("AEGIS_RUNTIME_DIR", "runtime"),
        os.getenv("AEGIS_GATEWAY_URL") or deployment.get("gateway_url", ""),
    )
