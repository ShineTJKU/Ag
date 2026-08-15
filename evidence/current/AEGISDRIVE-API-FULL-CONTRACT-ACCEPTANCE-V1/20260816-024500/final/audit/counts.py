# -*- coding: utf-8 -*-
"""Annotate superseded fixture-error records and print final authoritative counts."""
import json, os
from collections import Counter

AUD = r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500\final\audit"
p = os.path.join(AUD, "audit_results.jsonl")
rows = []
with open(p, encoding="utf-8") as f:
    for line in f:
        line = line.strip()
        if not line:
            continue
        x = json.loads(line)
        if x["api_id"] == "API-OTA-006" and x["case"] == "release_upload_200" and x["result"] == "FAIL":
            x["fixture_error"] = True
            x["superseded_by"] = "ota_rerun_results.jsonl (publisher prefix OTA_PUBLISHER_ACC_AUD -> 200)"
        if x["api_id"] == "API-OTA-023" and x["case"] == "create_campaign_DRAFT" and x["result"] == "FAIL":
            x["fixture_error"] = True
            x["superseded_by"] = "ota_rerun_results.jsonl (release existed -> DRAFT)"
        rows.append(x)
with open(p, "w", encoding="utf-8") as f:
    for x in rows:
        f.write(json.dumps(x, ensure_ascii=False) + "\n")

non_matrix = [x for x in rows if x["flow"] != "matrix" and not x.get("fixture_error")]
e2e_recs = [x for x in non_matrix if x["source"] == "e2e-drivers"]
directed = [x for x in non_matrix if x["source"] != "e2e-drivers"]
c_dir = Counter(x["result"] for x in directed)
c_e2e = Counter(x["result"] for x in e2e_recs)
print("DIRECTED (authoritative):", len(directed), dict(c_dir))
print("E2E-DRIVER records:", len(e2e_recs), dict(c_e2e))
print("\nDirected by flow:")
fc = Counter((x["flow"], x["result"]) for x in directed)
for k in sorted(fc):
    print(" ", k, fc[k])
print("\nTotal (matrix + directed + e2e):", 831 + len(directed) + len(e2e_recs))
