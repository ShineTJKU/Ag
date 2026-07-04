"""
Docker packaging script for the Go Cloud API (docker-cloud-api).
Run from project root: python scripts/_do_docker_package.py
"""

import hashlib
import json
import os
import subprocess
import sys
from datetime import datetime, timezone

PROJECT_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BUILD_DIR = os.path.join(PROJECT_ROOT, "build")
IMAGE_NAME = "docker-cloud-api"
TAG = "latest"
FULL_IMAGE = f"{IMAGE_NAME}:{TAG}"
TAR_NAME = "aegis-cloud-api-go-image.tar"
TAR_PATH = os.path.join(BUILD_DIR, TAR_NAME)
SHA256SUMS_PATH = os.path.join(BUILD_DIR, "SHA256SUMS")
MANIFEST_PATH = os.path.join(BUILD_DIR, "package_manifest.json")

PACKAGE_NAME = "aegis-cloud-api-go-image"
DOCKERFILE = "apps/cloud-api-go/Dockerfile"
COMPOSE_FILE = "infra/docker/docker-compose.platform-cloudchain.yml"
ENTRYPOINT = "./cloud-api"
RUNTIME_TYPE = "go-binary"
RELEASE_ID = "FINAL-GO-ENCAB-001"


def run(cmd, capture=True, cwd=None):
    """Run a shell command and return stdout."""
    result = subprocess.run(
        cmd,
        shell=True,
        capture_output=capture,
        text=True,
        cwd=cwd or PROJECT_ROOT,
    )
    if not capture:
        return ""
    if result.returncode != 0:
        print(f"  [ERROR] Command failed: {cmd}")
        print(f"  stderr: {result.stderr}")
        sys.exit(1)
    return result.stdout.strip()


def sha256_file(path):
    """Compute SHA-256 hex digest of a file."""
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest().upper()


def get_file_size(path):
    """Return file size in bytes."""
    return os.path.getsize(path)


def try_docker_inspect():
    """Try to get Go version from docker image inspect labels or env."""
    try:
        output = run(f'docker image inspect {FULL_IMAGE} --format "{{{{json .}}}}"')
        data = json.loads(output)
        # Try to find Go version from labels
        labels = data.get("Config", {}).get("Labels", {}) or {}
        for key, val in labels.items():
            if "go" in key.lower() and val:
                return val
        # Try env vars
        env_list = data.get("Config", {}).get("Env", []) or []
        for env in env_list:
            if env.startswith("GOLANG_VERSION=") or env.startswith("GO_VERSION="):
                return env.split("=", 1)[1]
    except Exception as e:
        print(f"  [WARN] docker inspect failed: {e}")
    return None


def try_docker_save():
    """Save the docker image to a tar file."""
    print(f"[1/5] Saving Docker image {FULL_IMAGE} -> {TAR_PATH}")
    try:
        output = run(f'docker save {FULL_IMAGE} -o "{TAR_PATH}"', capture=False)
    except SystemExit:
        print("  [WARN] docker save failed — is the image built?")
        return False
    if not os.path.exists(TAR_PATH) or get_file_size(TAR_PATH) == 0:
        print("  [WARN] Tar file is empty or missing after save.")
        return False
    print(f"  OK — {get_file_size(TAR_PATH)} bytes")
    return True


def generate_sha256sums(sha):
    """Write SHA256SUMS file."""
    print(f"[2/5] Generating {SHA256SUMS_PATH}")
    content = f"{sha}  {TAR_NAME}\n"
    with open(SHA256SUMS_PATH, "w") as f:
        f.write(content)
    print(f"  OK — {sha}")


def generate_manifest(sha, size_bytes):
    """Write package_manifest.json."""
    print(f"[3/5] Generating {MANIFEST_PATH}")
    go_version = try_docker_inspect() or "1.24"  # fallback from Dockerfile

    manifest = {
        "package_name": PACKAGE_NAME,
        "image_name": IMAGE_NAME,
        "tag": TAG,
        "tar_path": os.path.join("build", TAR_NAME),
        "sha256": sha,
        "size_bytes": size_bytes,
        "created_at": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "go_version": go_version,
        "dockerfile": DOCKERFILE,
        "compose_file": COMPOSE_FILE,
        "entrypoint": ENTRYPOINT,
        "runtime_type": RUNTIME_TYPE,
        "release_id": RELEASE_ID,
    }

    with open(MANIFEST_PATH, "w") as f:
        json.dump(manifest, f, indent=2)
        f.write("\n")

    print(f"  OK — {len(json.dumps(manifest))} bytes JSON")


def verify(sha):
    """Verify all outputs."""
    print("[4/5] Verifying outputs…")
    errors = []

    # 1. Tar file exists and size > 0
    if os.path.exists(TAR_PATH) and get_file_size(TAR_PATH) > 0:
        print(f"  [PASS] Tar file exists: {get_file_size(TAR_PATH)} bytes")
    else:
        msg = f"Tar file missing or empty: {TAR_PATH}"
        print(f"  [FAIL] {msg}")
        errors.append(msg)

    # 2. SHA256SUMS exists
    if os.path.exists(SHA256SUMS_PATH):
        print(f"  [PASS] SHA256SUMS exists")
    else:
        msg = f"SHA256SUMS missing: {SHA256SUMS_PATH}"
        print(f"  [FAIL] {msg}")
        errors.append(msg)

    # 3. Manifest exists and is valid JSON
    if os.path.exists(MANIFEST_PATH):
        try:
            with open(MANIFEST_PATH) as f:
                m = json.load(f)
            print(f"  [PASS] package_manifest.json exists and is valid JSON")
        except json.JSONDecodeError as e:
            msg = f"package_manifest.json is invalid JSON: {e}"
            print(f"  [FAIL] {msg}")
            errors.append(msg)
    else:
        msg = f"package_manifest.json missing: {MANIFEST_PATH}"
        print(f"  [FAIL] {msg}")
        errors.append(msg)

    # 4. SHA-256 consistency
    try:
        with open(SHA256SUMS_PATH) as f:
            sums_content = f.read().strip()
        sums_sha = sums_content.split()[0].upper()
    except Exception:
        sums_sha = None

    try:
        with open(MANIFEST_PATH) as f:
            manifest_sha = json.load(f).get("sha256", "").upper()
    except Exception:
        manifest_sha = None

    if sha == sums_sha == manifest_sha:
        print(f"  [PASS] SHA-256 consistent: tar={sha[:16]}…, SUMS={sums_sha[:16]}…, manifest={manifest_sha[:16]}…")
    else:
        msg = f"SHA-256 mismatch — tar={sha}, sums={sums_sha}, manifest={manifest_sha}"
        print(f"  [FAIL] {msg}")
        errors.append(msg)

    if errors:
        print(f"\n[5/5] RESULT: {len(errors)} verification error(s)")
        for e in errors:
            print(f"  - {e}")
        return False
    else:
        print("\n[5/5] RESULT: ALL PASS")
        return True


def main():
    os.makedirs(BUILD_DIR, exist_ok=True)

    # Step 1: Save Docker image
    if not try_docker_save():
        print("[ABORT] Docker save failed. Build the image first.")
        sys.exit(1)

    # Step 2: Compute SHA-256
    print("[*] Computing SHA-256 of tar…")
    sha = sha256_file(TAR_PATH)
    size_bytes = get_file_size(TAR_PATH)

    # Step 3: Generate SHA256SUMS
    generate_sha256sums(sha)

    # Step 4: Generate manifest
    generate_manifest(sha, size_bytes)

    # Step 5: Verify
    success = verify(sha)
    sys.exit(0 if success else 1)


if __name__ == "__main__":
    main()
