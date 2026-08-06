"""validate_task_package.py — closed task package completeness gate.

Every task file under tasks/** must contain:
  - five-dimension status fields (decision/implementation/validation/
    integration/acceptance) + final_status + commit
  - base_commit (full sha, hex)
  - max_remediation_rounds
  - sections: 允许修改 / 禁止修改 / 验收命令 / 必须产生的证据 / 审计要求
  - allowed status values per field
"""
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gate_common import die, REPO_ROOT

STATE_OK = {"NOT_STARTED", "IN_PROGRESS", "COMPLETED"}
VALIDATION_OK = {"UNTESTED", "VALIDATED", "REJECTED"}
INTEGRATION_OK = {"NOT_COMMITTED", "PENDING_COMMIT", "COMMITTED", "APPLIED"}
ACCEPTANCE_OK = {"NOT_REVIEWED", "AUDIT_FAILED", "AUDIT_PASSED", "ACCEPTED"}
FINAL_OK = {"NOT_STARTED", "READY_FOR_COMMIT", "ACCEPTED", "REJECTED", "SKIPPED"}

REQUIRED_SECTIONS = ["允许修改", "禁止修改", "验收命令", "必须产生的证据", "审计要求"]
FIELD_RE = re.compile(r"^\|\s*(\w+)\s*\|\s*(.+?)\s*\|$")

problems = []
tasks = []

for top in ("active", "authorized", "blocked", "completed"):
    base = os.path.join(REPO_ROOT, "tasks", top)
    if not os.path.isdir(base):
        continue
    for fn in sorted(os.listdir(base)):
        if fn.endswith(".md"):
            tasks.append((os.path.join("tasks", top, fn), fn))

if not tasks:
    die("FAIL", "no task files found under tasks/")

for path, fn in tasks:
    with open(os.path.join(REPO_ROOT, path), encoding="utf-8") as f:
        text = f.read()

    if not re.match(r"^#\s*TASK:\s*\S+", text):
        problems.append(f"{path}: missing '# TASK: <id>' title")

    table = {}
    for line in text.splitlines():
        m = FIELD_RE.match(line)
        if m:
            table[m.group(1)] = m.group(2)

    for field, ok in (("decision_status", {"RATIFIED", "NOT_RATIFIED"}),
                      ("implementation_status", STATE_OK),
                      ("validation_status", VALIDATION_OK),
                      ("integration_status", INTEGRATION_OK),
                      ("acceptance_status", ACCEPTANCE_OK),
                      ("final_status", FINAL_OK)):
        v = table.get(field)
        if v is None:
            problems.append(f"{path}: missing field {field}")
        elif v not in ok:
            problems.append(f"{path}: field {field} invalid value {v!r}")

    base_commit = table.get("base_commit")
    if not base_commit or not re.fullmatch(r"[0-9a-f]{7,40}", base_commit):
        problems.append(f"{path}: base_commit missing or invalid {base_commit!r}")

    if "max_remediation_rounds" not in table:
        problems.append(f"{path}: missing max_remediation_rounds")

    for sec in REQUIRED_SECTIONS:
        if f"## {sec}" not in text:
            problems.append(f"{path}: missing section '{sec}'")

    final = table.get("final_status")
    if final == "ACCEPTED":
        if not table.get("commit"):
            problems.append(f"{path}: final ACCEPTED but commit empty")
        if table.get("integration_status") != "APPLIED":
            problems.append(f"{path}: final ACCEPTED but integration_status "
                            f"!= APPLIED ({table.get('integration_status')})")
    if final == "READY_FOR_COMMIT":
        if table.get("integration_status") not in ("NOT_COMMITTED", "PENDING_COMMIT",
                                                   "COMMITTED"):
            problems.append(f"{path}: READY_FOR_COMMIT but integration_status "
                            f"{table.get('integration_status')}")
        if table.get("integration_status") == "COMMITTED" and not table.get("commit"):
            problems.append(f"{path}: integration COMMITTED but commit empty")

if problems:
    for p in problems:
        print(f"  - {p}")
    die("FAIL", f"validate_task_package: {len(problems)} violation(s)")
die("PASS", f"validate_task_package: {len(tasks)} task(s) well-formed")
