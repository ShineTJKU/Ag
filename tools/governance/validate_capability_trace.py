"""validate_capability_trace.py — capability traceability gate.

Every capability leaf must carry the six trace fields:
  requirements / architecture / implementation_paths / test_cases /
  evidence_paths / acceptance_decision

Rules:
  - ACCEPTED requires non-empty evidence_paths AND acceptance_decision != NOT_TAKEN
  - VALIDATED requires non-empty test_cases
  - implementation_paths must point at existing files/dirs
  - acceptance_wave must reference a leaf in acceptance_waves and the reverse
    mapping must be consistent
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gate_common import die, load_yaml, CAP_STATES, REPO_ROOT

TRACE_FIELDS = ["requirements", "architecture", "implementation_paths",
                "test_cases", "evidence_paths", "acceptance_decision"]

caps = load_yaml("docs/project-management/capabilities.yaml")
problems = []

leaves = {}
for domain in caps.get("capabilities", {}).values():
    if not isinstance(domain, dict):
        continue
    for name, leaf in domain.items():
        if name in ("name", "note") or not isinstance(leaf, dict):
            continue
        leaves[name] = leaf

for name, leaf in leaves.items():
    st = leaf.get("status")
    if st not in CAP_STATES:
        problems.append(f"{name}: invalid status {st!r}")
        continue
    for field in TRACE_FIELDS:
        if field not in leaf:
            problems.append(f"{name}: missing trace field {field}")
    paths = leaf.get("implementation_paths") or []
    if st in ("VALIDATED", "ACCEPTED", "IMPLEMENTED_VERIFIED"):
        for p in paths:
            if not os.path.exists(os.path.join(REPO_ROOT, p)):
                problems.append(f"{name}: implementation_path missing {p}")
    if st == "ACCEPTED":
        if not leaf.get("evidence_paths"):
            problems.append(f"{name}: ACCEPTED requires evidence_paths")
        if leaf.get("acceptance_decision") in (None, "NOT_TAKEN"):
            problems.append(f"{name}: ACCEPTED requires acceptance_decision != NOT_TAKEN")
    if st == "VALIDATED":
        if not leaf.get("test_cases"):
            problems.append(f"{name}: VALIDATED requires test_cases")

# wave mapping consistency
import re as _re
waves = caps.get("acceptance_waves", {})
for wname, members in waves.items():
    if wname == "note" or not isinstance(members, list):
        continue
    mnum = _re.search(r"wave[_-]?(\d+)", wname)
    if not mnum:
        continue
    expected_wave = mnum.group(1)
    for m in members:
        if m not in leaves:
            problems.append(f"wave {wname}: references unknown leaf {m}")
        else:
            declared = leaves[m].get("acceptance_wave")
            if declared is not None and str(declared) != expected_wave:
                problems.append(f"{m}: acceptance_wave {declared} != wave list "
                                f"position {expected_wave}")

# summary consistency
summary = caps.get("summary", {})
if summary.get("total") != len(leaves):
    problems.append(f"summary.total {summary.get('total')} != leaves {len(leaves)}")

if problems:
    for p in problems:
        print(f"  - {p}")
    die("FAIL", f"validate_capability_trace: {len(problems)} violation(s)")
die("PASS", f"validate_capability_trace: {len(leaves)} leaves fully traced")
