"""Export AegisDrive source snapshot as a timestamped zip archive."""
import os
import re
import zipfile
from datetime import datetime

PROJECT_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TIMESTAMP = datetime.now().strftime("%Y%m%d_%H%M%S")
OUTPUT = os.path.join(PROJECT_ROOT, f"AegisDrive_source_snapshot_{TIMESTAMP}.zip")

# Exclusion patterns (fnmatch-style)
EXCLUDE_PATTERNS = [
    "node_modules",
    "dist",
    "build",
    "build-runtime",
    "__pycache__",
    ".pytest_cache",
    ".git",
    "*.log",
    "_temp_clone_*",
    "_tmp_*",
    "AegisDrive_source_snapshot_*.zip",
    "*.exe",
    "*.pyc",
    "*.pyd",
]

def is_excluded(name: str) -> bool:
    for pat in EXCLUDE_PATTERNS:
        if pat.startswith("*."):
            if name.endswith(pat[1:]) or name == pat[2:]:
                return True
        elif pat.startswith("*") and pat.endswith("*"):
            if pat[1:-1] in name:
                return True
        elif pat.startswith("*"):
            if name.endswith(pat[1:]):
                return True
        elif pat.endswith("*"):
            if name.startswith(pat[:-1]):
                return True
        elif name == pat:
            return True
    # Windows special device names
    if name.upper() in ("NUL", "CON", "PRN", "AUX"):
        return True
    return False

print(f"Project root : {PROJECT_ROOT}")
print(f"Output       : {OUTPUT}")
print(f"Excluding    : {EXCLUDE_PATTERNS}")

included = 0
excluded = 0
total_size = 0

with zipfile.ZipFile(OUTPUT, "w", zipfile.ZIP_DEFLATED) as zf:
    for root, dirs, files in os.walk(PROJECT_ROOT):
        # Filter directories in-place
        dirs[:] = [d for d in dirs if not is_excluded(d)]
        
        for f in files:
            if is_excluded(f):
                excluded += 1
                continue
            filepath = os.path.join(root, f)
            arcname = os.path.relpath(filepath, PROJECT_ROOT)
            try:
                zf.write(filepath, arcname)
                included += 1
                total_size += os.path.getsize(filepath)
            except OSError:
                excluded += 1

file_size_mb = os.path.getsize(OUTPUT) / (1024 * 1024)
print()
print("=== Source Snapshot Created ===")
print(f"  Path         : {OUTPUT}")
print(f"  Size         : {file_size_mb:.2f} MB")
print(f"  Files        : {included} included, {excluded} excluded")
print(f"  Total size   : {total_size / (1024*1024):.2f} MB uncompressed")
print("==============================")
print(OUTPUT)
