from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parent
EXTRA_PATHS = [
    ROOT / "apps" / "testbench",
    ROOT / "apps" / "cloud-api",
    ROOT / "apps" / "signal-hub",
    ROOT / "packages" / "core",
    ROOT / "packages" / "chain",
    ROOT / "packages" / "identity",
    ROOT / "packages" / "authorization",
    ROOT / "packages" / "ota",
    ROOT / "packages" / "digital-key",
    ROOT / "packages" / "v2x",
    ROOT / "packages" / "evidence",
    ROOT / "packages" / "scenarios",
    ROOT / "packages" / "reporting",
    ROOT / "packages" / "vehicle-twin",
    ROOT / "packages" / "signalfabric",
]
for path in EXTRA_PATHS:
    if path.exists():
        text = str(path)
        if text not in sys.path:
            sys.path.insert(0, text)
