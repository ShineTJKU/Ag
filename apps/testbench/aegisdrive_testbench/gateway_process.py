from __future__ import annotations

import os
from pathlib import Path
import subprocess
import time

import requests


ROOT = Path(__file__).resolve().parents[3]
BUILD_DIR = ROOT / "apps" / "gateway-cpp" / "build"
EXE_PATH = BUILD_DIR / "Release" / "aegisdrive_gateway.exe"
GATEWAY_BASE_URL = "http://127.0.0.1:8200"
READINESS_TIMEOUT_SECONDS = float(os.getenv("AEGIS_GATEWAY_READINESS_TIMEOUT", "8"))
READINESS_RETRIES = int(os.getenv("AEGIS_GATEWAY_REQUEST_RETRIES", "2"))
RUNTIME_DIR = ROOT / "runtime" / "gateway" / "ota"
GATEWAY_LOG_PATH = RUNTIME_DIR / "gateway-process.log"

LAST_GATEWAY_READINESS = {
    "gateway_startup_time_ms": None,
    "readiness_attempts": 0,
    "last_error": None,
    "source": "unknown",
}
LAST_GATEWAY_LOG_HANDLE = None


def build_gateway() -> tuple[bool, str]:
    configure = subprocess.run(["cmake", "-S", str(ROOT / "apps" / "gateway-cpp"), "-B", str(BUILD_DIR)], cwd=ROOT, capture_output=True, text=True)
    if configure.returncode != 0:
        return False, configure.stderr or configure.stdout
    build = subprocess.run(["cmake", "--build", str(BUILD_DIR), "--config", "Release"], cwd=ROOT, capture_output=True, text=True)
    return build.returncode == 0, (build.stderr or "") + (build.stdout or "")


def wait_for_gateway(url: str, timeout: float = READINESS_TIMEOUT_SECONDS) -> bool:
    end = time.time() + timeout
    attempts = 0
    last_error = None
    while time.time() < end:
        attempts += 1
        try:
            response = requests.get(url.rstrip("/") + "/health", timeout=1)
            if response.ok:
                LAST_GATEWAY_READINESS["readiness_attempts"] = attempts
                LAST_GATEWAY_READINESS["last_error"] = None
                return True
        except Exception as exc:
            last_error = str(exc)
        time.sleep(0.5)
    LAST_GATEWAY_READINESS["readiness_attempts"] = attempts
    LAST_GATEWAY_READINESS["last_error"] = last_error
    return False


def start_gateway() -> tuple[subprocess.Popen | str | None, str | None]:
    global LAST_GATEWAY_LOG_HANDLE
    if wait_for_gateway(GATEWAY_BASE_URL, timeout=1.0):
        LAST_GATEWAY_READINESS["source"] = "external"
        LAST_GATEWAY_READINESS["gateway_startup_time_ms"] = 0
        return "external", None
    env = os.environ.copy()
    env.setdefault("AEGIS_GATEWAY_PORT", "8200")
    env.setdefault("AEGIS_GATEWAY_RUNTIME_DIR", str(RUNTIME_DIR))
    if not EXE_PATH.exists():
        ok, output = build_gateway()
        if not ok:
            LAST_GATEWAY_READINESS["source"] = "build_failed"
            LAST_GATEWAY_READINESS["last_error"] = output
            return None, output
    started = time.time()
    RUNTIME_DIR.mkdir(parents=True, exist_ok=True)
    log_handle = open(GATEWAY_LOG_PATH, "a", encoding="utf-8")
    LAST_GATEWAY_LOG_HANDLE = log_handle
    proc = subprocess.Popen([str(EXE_PATH)], cwd=ROOT, stdout=log_handle, stderr=subprocess.STDOUT, env=env)
    LAST_GATEWAY_READINESS["source"] = "spawned"
    if not wait_for_gateway(GATEWAY_BASE_URL):
        proc.terminate()
        LAST_GATEWAY_READINESS["gateway_startup_time_ms"] = int((time.time() - started) * 1000)
        log_handle.close()
        LAST_GATEWAY_LOG_HANDLE = None
        return None, "gateway_health_timeout"
    LAST_GATEWAY_READINESS["gateway_startup_time_ms"] = int((time.time() - started) * 1000)
    return proc, None


def stop_gateway(proc: subprocess.Popen | str | None) -> None:
    global LAST_GATEWAY_LOG_HANDLE
    if isinstance(proc, str):
        return
    if proc and proc.poll() is None:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
    if LAST_GATEWAY_LOG_HANDLE is not None:
        LAST_GATEWAY_LOG_HANDLE.close()
        LAST_GATEWAY_LOG_HANDLE = None


def get_gateway_readiness() -> dict:
    return dict(LAST_GATEWAY_READINESS)


def gateway_request(method: str, path: str, **kwargs):
    retries = kwargs.pop("retries", READINESS_RETRIES)
    retry_delay = kwargs.pop("retry_delay", 0.2)
    timeout = kwargs.pop("timeout", 5)
    last_exc = None
    for attempt in range(retries + 1):
        try:
            return requests.request(method, GATEWAY_BASE_URL + path, timeout=timeout, **kwargs)
        except (requests.ConnectionError, requests.Timeout) as exc:
            last_exc = exc
            LAST_GATEWAY_READINESS["last_error"] = str(exc)
            if attempt >= retries:
                raise
            time.sleep(retry_delay)
    raise last_exc
