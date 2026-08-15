# -*- coding: utf-8 -*-
"""Anchor honesty replay v2: explicit canonical events only."""
import sys, json, time
sys.path.insert(0, r"C:\Users\29170\Desktop\AegisDrive\tools\api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures

RESULTS = []
def rec(api_id, flow, name, expected, actual, ok, detail=""):
    r = {"api_id": api_id, "flow": flow, "case": name, "expected": expected,
         "actual": actual, "result": "PASS" if ok else "FAIL", "detail": detail[:400],
         "ts": time.strftime("%Y-%m-%dT%H:%M:%SZ")}
    RESULTS.append(r)
    print(("PASS " if ok else "FAIL ") + api_id + " " + name + " | expected=" + str(expected) + " actual=" + str(actual) + " | " + detail[:200])

admin = ApiClient(config.BASE)
admin.login(config.ADMIN_USER, config.ADMIN_PASS)

# canonical events from the audit gateway (PostEvent-written rows) + gateway events
cols, rows = fixtures.query("SELECT evidence_id, event_type, anchor_status, batch_id, event_hash FROM evidence_events WHERE gateway_id=%s AND anchor_status IN ('PENDING','UPLOADED') AND event_hash REGEXP '^[0-9a-f]{64}$' ORDER BY seq ASC LIMIT 5", ("GATEWAY_EV_21422",))
print("canonical eligible events:", [(r[0], r[1], r[2]) for r in rows])
eids = [r[0] for r in rows]
if not eids:
    print("NO ELIGIBLE EVENTS - SKIP"); sys.exit(0)
st, p = admin.post("/api/v1/evidence/batch-anchor", {"evidence_ids": eids})
d = p.get("data", {}) if st == 200 else {}
rec("API-EVIDENCE-009", "anchor", "batch_anchor_explicit_200", 200, st, st == 200, json.dumps(p)[:400])
ast = d.get("anchor_status", "")
cst = d.get("chain_submit_status", "")
txh = d.get("tx_hash", "")
blk = d.get("block_number", "")
if ast == "ANCHORED":
    ok_honest = bool(txh) and bool(blk)
elif ast == "FAILED":
    ok_honest = bool(txh) or bool(d.get("anchor_error"))
else:
    ok_honest = ast in ("PENDING_RECEIPT", "BATCHED", "CHAIN_UNAVAILABLE")
rec("API-EVIDENCE-009", "anchor", "batch_anchor_honesty", "honest (ANCHORED only w/ real receipt)",
    "anchor_status=" + str(ast) + " chain_submit=" + str(cst) + " tx=" + str(txh) + " blk=" + str(blk) + " err=" + str(d.get('anchor_error')),
    ok_honest, json.dumps(p)[:300])

cols, rows = fixtures.query("SELECT id, anchor_type, subject_id, anchor_status, tx_hash, block_number, error_message FROM chain_anchors ORDER BY id DESC LIMIT 5")
print("chain_anchors tail:", rows)
rec("ANCHOR-DB", "anchor", "chain_anchors_rows_after", ">=1 row", len(rows), len(rows) > 0, str(rows[:3])[:250])

cols, rows = fixtures.query("SELECT evidence_id, anchor_status, tx_hash, block_number FROM evidence_events WHERE evidence_id IN (%s)" % ",".join([repr(x) for x in eids]))
print("events after anchor:", rows)
for (eid, ast2, tx2, blk2) in rows:
    honest2 = ast2 != "ANCHORED" or (tx2 and blk2)
    rec("API-EVIDENCE-009", "anchor", "event_db_honest_" + eid[:8], "no ANCHORED w/o tx",
        "anchor_status=" + str(ast2) + " tx=" + str(tx2) + " blk=" + str(blk2), honest2, "")

fails = [x for x in RESULTS if x["result"] == "FAIL"]
print("" + chr(10) + "ANCHOR REPLAY v2 total=" + str(len(RESULTS)) + " pass=" + str(len(RESULTS) - len(fails)) + " fail=" + str(len(fails)))
with open(r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500\final\audit\anchor_results.jsonl", "w", encoding="utf-8") as f:
    for x in RESULTS:
        f.write(json.dumps(x, ensure_ascii=False) + chr(10))
