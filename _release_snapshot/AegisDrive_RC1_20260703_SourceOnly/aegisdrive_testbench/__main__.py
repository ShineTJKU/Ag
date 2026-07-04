from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[1]
EXTRA_PATHS = [
    ROOT / "apps" / "testbench",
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
    text = str(path)
    if text not in sys.path:
        sys.path.insert(0, text)

from apps.testbench.aegisdrive_testbench.cli import main

if __name__ == "__main__":
    main()
