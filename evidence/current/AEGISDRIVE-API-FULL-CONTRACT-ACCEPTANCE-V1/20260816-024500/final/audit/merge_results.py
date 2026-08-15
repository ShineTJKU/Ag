# -*- coding: utf-8 -*-
"""Merge all audit replay result JSONL into a single audit_results.jsonl,\n
and print a compact summary for the report."""
import json, os

AUD = r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500\final\audit"
srcs = ["directed_results.jsonl", "ota_rerun_results.jsonl", "no_grant_results.jsonl", "anchor_results.jsonl"]
merged = []
for s in srcs:
    with open(os.path.join(AUD, s), encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            x = json.loads(line)
            x["source"] = s
            merged.append(x)

# matrix summary (831 cases) as one aggregate record
with open(os.path.join(AUD, "matrix", "test_matrix", "round2", "matrix_summary.json"), encoding="utf-8") as f:
    ms = json.load(f)
merged.append({"api_id": "MATRIX", "flow": "matrix", "case": "generic_auth_authz_matrix_round2",
              "expected": "all PASS", "actual": "total=" + str(ms["total_cases"]) + " pass=" + str(ms["pass"]) + " fail=" + str(ms["fail"]),
              "result": "PASS" if ms["fail"] == 0 else "FAIL", "detail": json.dumps(ms["by_case"]),
              "ts": "2026-08-16T00:00:00Z", "source": "matrix_summary.json"})

with open(os.path.join(AUD, "audit_results.jsonl"), "w", encoding="utf-8") as f:
    for x in merged:
        f.write(json.dumps(x, ensure_ascii=False) + "\n")

from collections import Counter
c = Counter(x["result"] for x in merged)
print("total replayed:", len(merged), dict(c))
# failures detail
for x in merged:
    if x["result"] == "FAIL":
        print("FAIL:", x["api_id"], x["case"], x["actual"], "|", x["detail"][:200])
# per-domain pass counts
dom = Counter((x["flow"], x["result"]) for x in merged if x["flow"] != "matrix")
for k, v in sorted(dom.items()):
    print(k, v)
