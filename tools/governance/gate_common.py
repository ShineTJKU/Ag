"""AegisDrive governance gate shared helpers.

Exit code contract (fail-closed):
  0 = PASS     all checks passed
  1 = FAIL     a rule was violated
  2 = ERROR    validator crashed / unusable input (never counts as PASS)
  3 = BLOCKED  dependency missing (e.g. git not available, yaml not installed)
"""
import os
import re
import subprocess
import sys

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

VALID_RESULTS = {"PASS", "FAIL", "ERROR", "BLOCKED", "SKIPPED", "DISABLED"}
CAP_STATES = {
    "DISCOVERED", "CLAIMED_IMPLEMENTED", "IMPLEMENTED_VERIFIED",
    "VALIDATED", "ACCEPTED", "REJECTED", "SUPERSEDED", "BLOCKED",
}
TASK_FINAL_STATES = {"NOT_STARTED", "READY_FOR_COMMIT", "ACCEPTED"}

EXIT = {"PASS": 0, "FAIL": 1, "ERROR": 2, "BLOCKED": 3}


def die(result, message):
    print(f"[{result}] {message}")
    sys.exit(EXIT[result])


def git(args):
    try:
        out = subprocess.run(["git"] + args, capture_output=True, text=True,
                             cwd=REPO_ROOT, check=True)
        return out.stdout
    except FileNotFoundError:
        die("BLOCKED", "git not found in PATH")
    except subprocess.CalledProcessError as e:
        die("ERROR", f"git {' '.join(args)} failed: {e.stderr.strip()}")


def load_yaml(path):
    try:
        import yaml
    except ImportError:
        die("BLOCKED", "pyyaml not installed")
    full = os.path.join(REPO_ROOT, path)
    if not os.path.isfile(full):
        die("BLOCKED", f"missing state file: {path}")
    try:
        with open(full, encoding="utf-8") as f:
            return yaml.safe_load(f)
    except Exception as e:
        die("ERROR", f"cannot parse {path}: {e}")


def parse_md_table(file_path):
    """Parse a markdown pipe table into {key: value}. Best effort.

    Handles both '| a | b |' and '| a | b | c |' rows; skips header and
    separator rows. Only the first two cells are used.
    """
    result = {}
    full = os.path.join(REPO_ROOT, file_path)
    if not os.path.isfile(full):
        return result
    with open(full, encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line.startswith("|"):
                continue
            cells = [c.strip() for c in line.strip("|").split("|")]
            if len(cells) < 2:
                continue
            key, val = cells[0], cells[1]
            if key in ("字段", "Key") or set(val) <= {"-", " "}:
                continue
            if key and val:
                result[key] = val
    return result


def walk_evidence_dirs():
    """Yield (evidence_root_abs, relative_path) for evidence dirs that contain files."""
    out = []
    base = os.path.join(REPO_ROOT, "evidence")
    for top in ("current", "archive"):
        root = os.path.join(base, top)
        if not os.path.isdir(root):
            continue
        for dirpath, _dirs, files in os.walk(root):
            if dirpath == root:
                continue
            if files:
                out.append((dirpath, os.path.relpath(dirpath, base)))
    return out


def commit_exists(commit):
    """True if commit resolves to an existing git object."""
    try:
        r = subprocess.run(["git", "rev-parse", "--verify", "--quiet",
                            commit + "^{commit}"],
                           capture_output=True, text=True, cwd=REPO_ROOT)
        return r.returncode == 0
    except FileNotFoundError:
        die("BLOCKED", "git not found in PATH")
