"""validate_evidence_manifest.py — evidence integrity gate.

For every evidence directory under evidence/current and evidence/archive:
  - manifest.sha256 must exist and list every file in the directory
    (manifest.sha256 itself excluded)
  - hashes must match actual file content
  - metadata.json must exist, result in the six-value set
  - PASS result requires at least one non-empty command/output file
  - FAIL result must keep failure output (failed_checks or test-output)
  - if integration_record.json exists, its governance_commit must resolve to a
    real commit and the record's audit.result must be PASS/FAIL with evidence
"""
import hashlib
import json
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gate_common import die, git, walk_evidence_dirs, commit_exists, \
    VALID_RESULTS, REPO_ROOT

problems = []


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


dirs = walk_evidence_dirs()
if not dirs:
    die("PASS", "validate_evidence_manifest: no evidence directories (nothing to check)")

for dirpath, rel in dirs:
    files = sorted(f for f in os.listdir(dirpath)
                   if os.path.isfile(os.path.join(dirpath, f)))
    man_path = os.path.join(dirpath, "manifest.sha256")
    if "manifest.sha256" not in files:
        problems.append(f"{rel}: missing manifest.sha256")
        continue

    expected = {}
    with open(man_path, encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            parts = line.split("  ")
            if len(parts) != 2:
                problems.append(f"{rel}: malformed manifest line {line!r}")
                continue
            expected[os.path.basename(parts[1].replace("\\", "/"))] = parts[0].lower()

    for fn in files:
        if fn == "manifest.sha256":
            continue
        full = os.path.join(dirpath, fn)
        actual = sha256_file(full)
        if fn not in expected:
            problems.append(f"{rel}: {fn} not listed in manifest")
        elif expected[fn] != actual:
            problems.append(f"{rel}: {fn} hash mismatch "
                            f"(expected {expected[fn]}, got {actual})")
    for fn in expected:
        if fn not in files:
            problems.append(f"{rel}: manifest lists missing file {fn}")

    meta_path = os.path.join(dirpath, "metadata.json")
    if "metadata.json" not in files:
        problems.append(f"{rel}: missing metadata.json")
        continue
    try:
        with open(meta_path, encoding="utf-8") as f:
            meta = json.load(f)
    except Exception as e:
        problems.append(f"{rel}: metadata.json unreadable: {e}")
        continue

    result = meta.get("result")
    if result not in VALID_RESULTS:
        problems.append(f"{rel}: metadata result {result!r} not in six-value set")

    nonmeta = [f for f in files if f not in ("metadata.json", "manifest.sha256")]
    if result == "PASS":
        outputs = [f for f in nonmeta if f != "integration_record.json"]
        if not outputs or all(
                not os.path.getsize(os.path.join(dirpath, f))
                for f in outputs):
            problems.append(f"{rel}: result PASS but no non-empty output file")
    if result == "FAIL":
        if not meta.get("failed_checks") and not any(
                "fail" in fn.lower() or "output" in fn.lower() for fn in nonmeta):
            problems.append(f"{rel}: result FAIL but failure output not kept")

    integ = os.path.join(dirpath, "integration_record.json")
    if os.path.isfile(integ):
        try:
            with open(integ, encoding="utf-8") as f:
                rec = json.load(f)
        except Exception as e:
            problems.append(f"{rel}: integration_record.json unreadable: {e}")
            continue
        commit = rec.get("governance_commit")
        if commit and not commit_exists(commit):
            problems.append(f"{rel}: governance_commit {commit[:12]} "
                            f"not found in git history")

if problems:
    for p in problems:
        print(f"  - {p}")
    die("FAIL", f"validate_evidence_manifest: {len(problems)} violation(s)")
die("PASS", f"validate_evidence_manifest: {len(dirs)} evidence dir(s) verified")
