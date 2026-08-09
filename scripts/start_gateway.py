"""Start AegisDrive Gateway C++ binary with correct environment variables."""
import subprocess
import os
import sys
import time
from datetime import datetime

ROOT = r"C:\Users\29170\Desktop\AegisDrive"
GATEWAY_EXE_CANDIDATES = [
    os.path.join(ROOT, r"cockpit-runtime\gateway-cpp\build\Release\aegisdrive_gateway.exe"),
    os.path.join(ROOT, r"cockpit-runtime\gateway-cpp\build\Debug\aegisdrive_gateway.exe"),
    os.path.join(ROOT, r"cockpit-runtime\gateway-cpp\build-evidence\Debug\aegisdrive_gateway.exe"),
]
GATEWAY_EXE = next((path for path in GATEWAY_EXE_CANDIDATES if os.path.exists(path)), GATEWAY_EXE_CANDIDATES[-1])
LOG_DIR = os.path.join(ROOT, "logs")
CLOUD_URL = os.environ.get("AEGIS_CLOUD_BASE_URL", "http://127.0.0.1:8001")
SIMULATOR_URL = os.environ.get("AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL", "http://127.0.0.1:18400")
GATEWAY_PORT = os.environ.get("AEGIS_GATEWAY_PORT", "18200")
GATEWAY_ID = os.environ.get("AEGIS_GATEWAY_ID", "GW-FLEET-001")
VEHICLE_ID = os.environ.get("AEGIS_VEHICLE_ID", os.environ.get("AEGIS_GATEWAY_VEHICLE_ID", "VH-FLEET-001"))

os.makedirs(LOG_DIR, exist_ok=True)

ts = datetime.now().strftime("%Y%m%d_%H%M%S")
stdout_log = os.path.join(LOG_DIR, f"gateway_stdout_{ts}.log")
stderr_log = os.path.join(LOG_DIR, f"gateway_stderr_{ts}.log")

env = os.environ.copy()
env["AEGIS_CLOUD_BASE_URL"] = CLOUD_URL
env["AEGIS_GATEWAY_BINDING_MODE"] = "CLOUD_API"
env["AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL"] = SIMULATOR_URL
env["AEGIS_GATEWAY_PORT"] = GATEWAY_PORT
env["AEGIS_GATEWAY_ID"] = GATEWAY_ID
env["AEGIS_VEHICLE_ID"] = VEHICLE_ID
env["AEGIS_GATEWAY_VEHICLE_ID"] = VEHICLE_ID
env.setdefault("AEGIS_CLOUD_AUDIT_USERNAME", "admin")
env.setdefault("AEGIS_CLOUD_AUDIT_PASSWORD", "AegisDrive@123456")
# DO NOT set AEGIS_GATEWAY_RUNTIME_PROFILE_PATH — let it use Cloud API directly

print(f"[{datetime.now().strftime('%H:%M:%S')}] Starting Gateway...")
print(f"  EXE: {GATEWAY_EXE}")
print(f"  CLOUD_URL: {CLOUD_URL}")
print(f"  SIMULATOR_URL: {SIMULATOR_URL}")
print(f"  GATEWAY_PORT: {GATEWAY_PORT}")
print(f"  GATEWAY_ID: {GATEWAY_ID}")
print(f"  VEHICLE_ID: {VEHICLE_ID}")

if not os.path.exists(GATEWAY_EXE):
    print(f"ERROR: Gateway executable not found at {GATEWAY_EXE}")
    sys.exit(1)

with open(stdout_log, "w") as out, open(stderr_log, "w") as err:
    proc = subprocess.Popen(
        [GATEWAY_EXE],
        env=env,
        stdout=out,
        stderr=err,
        cwd=ROOT,
    )

print(f"  PID: {proc.pid}")
print(f"  STDOUT: {stdout_log}")
print(f"  STDERR: {stderr_log}")

# Wait briefly and check if process is still alive
time.sleep(2)
poll = proc.poll()
if poll is not None:
    print(f"ERROR: Gateway exited immediately with code {poll}")
    # Print stderr
    with open(stderr_log) as f:
        print("STDERR:", f.read())
    sys.exit(1)

print(f"[{datetime.now().strftime('%H:%M:%S')}] Gateway started successfully (PID={proc.pid})")
