"""generate_governance_report.py — machine-readable progress summary.

Reads PROJECT.yaml, capabilities.yaml, task dirs, evidence dirs and prints a
compact report to stdout. Exit 0 (report generation itself is not a gate;
fail-closed on unreadable inputs).
"""
import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gate_common import die, load_yaml, parse_md_table, walk_evidence_dirs, REPO_ROOT

project = load_yaml("docs/project-management/PROJECT.yaml")
caps = load_yaml("docs/project-management/capabilities.yaml")

print("=" * 60)
print("AegisDrive Governance Report")
print("=" * 60)
print(f"project        : {project.get('project', {}).get('name')}")
print(f"baseline       : {project.get('project', {}).get('baseline')}")
print(f"governance     : {project.get('project', {}).get('governance_framework')}")
print(f"head_commit    : {project.get('project', {}).get('head_commit')}")
print("-" * 60)
print("Gates:")
for gname, g in project.get("gates", {}).items():
    print(f"  {gname:<24} {g.get('status','?'):<12} {g.get('objective','')[:40]}")
print("-" * 60)
print("Capabilities:")
leaves = []
for domain in caps.get("capabilities", {}).values():
    if not isinstance(domain, dict):
        continue
    for name, leaf in domain.items():
        if name in ("name", "note") or not isinstance(leaf, dict):
            continue
        leaves.append((name, leaf))
from collections import Counter
stat = Counter(l.get("status", "?") for _n, l in leaves)
for k, v in sorted(stat.items()):
    print(f"  {k:<24} {v}")
print(f"  {'total':<24} {len(leaves)}")
print("-" * 60)
print("Tasks:")
for top in ("authorized", "active", "blocked", "completed"):
    base = os.path.join(REPO_ROOT, "tasks", top)
    if not os.path.isdir(base):
        continue
    for fn in sorted(os.listdir(base)):
        if not fn.endswith(".md"):
            continue
        path = f"tasks/{top}/{fn}"
        t = parse_md_table(path)
        final = t.get("final_status", "?")
        integ = t.get("integration_status", "?")
        print(f"  [{top:<10}] {fn:<38} final={final:<15} integ={integ}")
print("-" * 60)
print("Evidence dirs:")
for dirpath, rel in walk_evidence_dirs():
    meta = os.path.join(dirpath, "metadata.json")
    result = "?"
    if os.path.isfile(meta):
        try:
            with open(meta, encoding="utf-8") as f:
                result = json.load(f).get("result", "?")
        except Exception:
            result = "UNREADABLE"
    print(f"  {rel:<70} {result}")
print("-" * 60)
print("Report generated. This is not a gate; run the five validators for gating.")
