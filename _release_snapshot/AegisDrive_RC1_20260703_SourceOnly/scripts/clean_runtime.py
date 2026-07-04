"""Clean runtime state before test."""
import shutil, json
from pathlib import Path

paths = [
    Path("runtime/gateway/ota/logs/ota-install.log"),
    Path("runtime/gateway/ota/latest_install.json"),
    Path("runtime/gateway/ota/slots/VEHICLE_001/slot_B.bin"),
    Path("runtime/gateway/ota/installs/ENCAB-001"),
]
for p in paths:
    if p.is_file():
        p.unlink()
        print(f"Removed: {p}")
    elif p.is_dir():
        shutil.rmtree(p)
        print(f"Removed dir: {p}")

slot_state_path = Path("runtime/gateway/ota/slots/VEHICLE_001/slot_state.json")
slot_state_path.write_text(json.dumps({
    "vehicle_id": "VEHICLE_001",
    "active_slot": "A",
    "active_slot_path": "runtime/gateway/ota/slots/VEHICLE_001/slot_A.bin",
    "inactive_slot": "B",
    "install_state": "idle",
    "active_version": "1.0.0",
}, indent=2))
print("Reset slot_state.json")
print("Runtime cleaned")
