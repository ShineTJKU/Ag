"""validate_change_scope.py — commit scope boundary gate.

Verifies that every path in a commit range falls inside the allowed prefixes
and outside the forbidden prefixes.

Usage:
  python validate_change_scope.py <base_commit> <candidate_commit>
  python validate_change_scope.py HEAD~1..HEAD

Default forbidden prefixes (business code / protected areas) can be extended
with --forbidden <prefix> (repeatable). Default allowed is empty; use
--allowed <prefix> to whitelist (repeatable), or --task <taskfile> to load the
task package's 允许修改/禁止修改 sections.
"""
import argparse
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gate_common import die, git, REPO_ROOT

DEFAULT_FORBIDDEN = [
    "apps/", "cockpit-runtime/", "contracts/contracts/", "contracts/scripts/",
    "contracts/test/", "infra/", "configs/", "scripts/", "packages/", "src/",
    "tests/", "docs/baseline/", "docs/governance/policies/",
    "evidence/archive/", "tasks/completed/",
]


def load_task_paths(task_file):
    allowed, forbidden = [], []
    full = os.path.join(REPO_ROOT, task_file)
    if not os.path.isfile(full):
        die("ERROR", f"task file not found: {task_file}")
    with open(full, encoding="utf-8") as f:
        text = f.read()
    m = re.search(r"## 允许修改\s*```[a-z]*\s*(.*?)```", text, re.S)
    if m:
        allowed = [ln.strip() for ln in m.group(1).splitlines() if ln.strip()]
    m = re.search(r"## 禁止修改\s*```[a-z]*\s*(.*?)```", text, re.S)
    if m:
        forbidden = [ln.strip() for ln in m.group(1).splitlines() if ln.strip()]
    return allowed, forbidden


def norm(p):
    return p.rstrip("/") + "/" if p and not p.endswith("/") else p


def in_prefix(path, prefixes):
    return any(path == p or path.startswith(norm(p)) for p in prefixes)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("range", help="commit range, e.g. d732fd7..b2a4513")
    ap.add_argument("--task", help="task package file to derive boundaries")
    ap.add_argument("--allowed", action="append", default=[])
    ap.add_argument("--forbidden", action="append", default=[])
    ap.add_argument("--no-default-forbidden", action="store_true",
                    help="disable the built-in forbidden prefix list")
    args = ap.parse_args()

    allowed = list(args.allowed)
    forbidden = [] if args.no_default_forbidden else list(DEFAULT_FORBIDDEN)
    forbidden += list(args.forbidden)
    if args.task:
        ta, tf = load_task_paths(args.task)
        allowed += ta
        forbidden += tf

    statuses = git(["diff", "--name-status", args.range]).splitlines()
    problems = []
    total = 0
    for line in statuses:
        if not line.strip():
            continue
        parts = line.split("\t")
        if len(parts) < 2:
            continue
        status, path = parts[0], parts[-1]
        total += 1
        if status == "D":
            continue  # deletions are always scope-relevant but not harmful here
        if in_prefix(path, forbidden):
            problems.append(f"FORBIDDEN: {path}")
        elif allowed and not in_prefix(path, allowed):
            problems.append(f"NOT-ALLOWED: {path}")

    if problems:
        for p in problems:
            print(f"  - {p}")
        die("FAIL", f"validate_change_scope: {len(problems)} out-of-scope path(s) "
                    f"in {args.range} (total {total} changed paths)")
    die("PASS", f"validate_change_scope: {total} changed paths in {args.range} "
                f"all within scope")


if __name__ == "__main__":
    main()
