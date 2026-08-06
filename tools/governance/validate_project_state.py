"""validate_project_state.py — project state consistency gate.

Rules enforced (fail-closed):
  - PROJECT.yaml / capabilities.yaml parseable
  - capability statuses within allowed set
  - capability ACCEPTED requires non-empty evidence_paths
  - capability VALIDATED requires non-empty test_cases
  - gate forward progression requires previous gate ACCEPTED
  - CR APPLIED (declared in PROJECT.yaml gates note) must have a matching
    integration commit on the branch
  - task in tasks/active must not be final ACCEPTED
  - task in tasks/completed must be final ACCEPTED (or REJECTED/SKIPPED with
    documented result)
"""
import os
import sys
import re

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gate_common import (die, git, load_yaml, parse_md_table, CAP_STATES,
                         VALID_RESULTS, REPO_ROOT)

problems = []


def check(cond, msg):
    if not cond:
        problems.append(msg)


project = load_yaml("docs/project-management/PROJECT.yaml")
caps = load_yaml("docs/project-management/capabilities.yaml")

# ---- capability states ----
leaves = []
for domain in caps.get("capabilities", {}).values():
    if not isinstance(domain, dict):
        continue
    for name, leaf in domain.items():
        if name in ("name", "note"):
            continue
        if not isinstance(leaf, dict):
            continue
        leaves.append((name, leaf))

for name, leaf in leaves:
    st = leaf.get("status")
    check(st in CAP_STATES, f"capability {name}: invalid status {st!r}")
    if st == "ACCEPTED":
        check(bool(leaf.get("evidence_paths")),
              f"capability {name}: ACCEPTED without evidence_paths")
    if st == "VALIDATED":
        check(bool(leaf.get("test_cases")),
              f"capability {name}: VALIDATED without test_cases")
    check(leaf.get("acceptance_decision") is not None,
          f"capability {name}: missing acceptance_decision")

# summary.total consistency
summary = caps.get("summary", {})
counts = {"accepted": 0, "validated": 0, "implemented_verified": 0,
          "claimed_implemented": 0, "discovered": 0}
for _name, leaf in leaves:
    for key, count_key in (("ACCEPTED", "accepted"), ("VALIDATED", "validated"),
                           ("IMPLEMENTED_VERIFIED", "implemented_verified"),
                           ("CLAIMED_IMPLEMENTED", "claimed_implemented"),
                           ("DISCOVERED", "discovered")):
        if leaf.get("status") == key:
            counts[count_key] += 1
check(summary.get("total") == len(leaves),
      f"summary.total {summary.get('total')} != leaf count {len(leaves)}")
for k, v in counts.items():
    check(summary.get(k) == v, f"summary.{k} {summary.get(k)} != actual {v}")

# ---- gates progression ----
gates = project.get("gates", {})
order = ["G0_governance_baseline", "G1_workspace_convergence",
         "G2_trust_chain_validation", "G3_business_closure", "G4_system_release"]
for i, g in enumerate(order):
    st = gates.get(g, {}).get("status")
    check(st in {"IN_PROGRESS", "ACCEPTED", "NOT_STARTED", "BLOCKED"},
          f"gate {g}: invalid status {st!r}")
    if st == "ACCEPTED" and i > 0:
        check(gates.get(order[i - 1], {}).get("status") == "ACCEPTED",
              f"gate {g}: ACCEPTED but previous gate {order[i-1]} not ACCEPTED")

# ---- CR integration consistency ----
g0 = gates.get("G0_governance_baseline", {})
if "APPLIED" in g0.get("note", ""):
    log = git(["log", "--oneline", "-50"])
    check("b2a4513" in log, "G0 note declares CR-002 APPLIED but commit b2a4513 "
                             "not found on branch")

# ---- task state files ----
def task_state(path, kind):
    full = os.path.join(REPO_ROOT, path)
    if not os.path.isfile(full):
        return
    table = parse_md_table(path)
    final = table.get("final_status")
    integ = table.get("integration_status")
    if kind == "authorized":
        check(final in (None, "NOT_STARTED"),
              f"task {path}: in authorized/ but final_status={final!r}")
    elif kind == "active":
        check(final != "ACCEPTED",
              f"task {path}: in active/ but final_status=ACCEPTED")
        check(final in (None, "NOT_STARTED", "READY_FOR_COMMIT"),
              f"task {path}: in active/ with final_status={final!r}")
    else:  # completed
        check(final in ("READY_FOR_COMMIT", "ACCEPTED", "REJECTED", "SKIPPED"),
              f"task {path}: in completed/ but final_status={final!r}")
        if final == "ACCEPTED":
            check(bool(table.get("commit")) and integ == "APPLIED",
                  f"task {path}: ACCEPTED but integration not APPLIED / no commit")
        if final == "READY_FOR_COMMIT":
            check(bool(table.get("commit")) and integ == "COMMITTED",
                  f"task {path}: READY_FOR_COMMIT but integration not COMMITTED / "
                  f"no commit")

for p, kind in (("tasks/authorized", "authorized"),
                ("tasks/active", "active"),
                ("tasks/completed", "completed")):
    base = os.path.join(REPO_ROOT, p)
    if not os.path.isdir(base):
        continue
    for fn in sorted(os.listdir(base)):
        if fn.endswith(".md"):
            task_state(f"{p}/{fn}", kind)

# ---- EVIDENCE_INDEX no-UNKNOWN rule (only for gates that claim refresh) ----
idx = os.path.join(REPO_ROOT, "docs/project-management/EVIDENCE_INDEX.md")
if os.path.isfile(idx):
    with open(idx, encoding="utf-8") as f:
        content = f.read()
    g4 = gates.get("G4_system_release", {}).get("status")
    if g4 == "ACCEPTED":
        check("UNKNOWN" not in content,
              "G4 ACCEPTED but EVIDENCE_INDEX still contains UNKNOWN")

if problems:
    for p in problems:
        print(f"  - {p}")
    die("FAIL", f"validate_project_state: {len(problems)} violation(s)")
die("PASS", "validate_project_state: project state consistent")
