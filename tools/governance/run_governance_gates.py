"""run_governance_gates.py — run all five validators in order.

Exit codes: 0 = all gates PASS, 1 = at least one gate FAIL,
2 = at least one gate ERROR, 3 = at least one gate BLOCKED.
Reports each gate's result and exit code.
"""
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
VALIDATORS = [
    "validate_project_state.py",
    "validate_task_package.py",
    ["validate_change_scope.py", "HEAD~1..HEAD",
     "--task", "tasks/completed/TASK-001-GOVFRAMEWORK.md",
     "--no-default-forbidden",
     "--allowed", "AGENTS.md",
     "--allowed", "docs/governance/",
     "--allowed", "docs/project-management/",
     "--allowed", "docs/audit/",
     "--allowed", "evidence/",
     "--allowed", "tasks/completed/TASK-001-GOVFRAMEWORK.md",
     "--forbidden", "apps/", "--forbidden", "cockpit-runtime/",
     "--forbidden", "contracts/contracts/", "--forbidden", "infra/",
     "--forbidden", "configs/", "--forbidden", "scripts/",
     "--forbidden", "packages/", "--forbidden", "src/", "--forbidden", "tests/"],
    "validate_evidence_manifest.py",
    "validate_capability_trace.py",
]

worst = 0
for v in VALIDATORS:
    cmd = v if isinstance(v, list) else [v]
    name = cmd[0]
    print(f"--- {name} ---")
    r = subprocess.run([sys.executable, os.path.join(HERE, name)] + cmd[1:],
                       capture_output=True, text=True)
    sys.stdout.write(r.stdout)
    if r.stderr:
        sys.stderr.write(r.stderr)
    print(f"exit={r.returncode}")
    if r.returncode > worst:
        worst = r.returncode

if worst == 0:
    print("ALL GOVERNANCE GATES PASS")
else:
    print(f"GOVERNANCE GATES: worst exit code = {worst}")
sys.exit(worst)
