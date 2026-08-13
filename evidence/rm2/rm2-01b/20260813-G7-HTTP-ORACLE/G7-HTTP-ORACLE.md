# RM2-01B G7 — HTTP Compatibility Oracle Facts (H1-H6)

**日期**：2026-08-13
**ORACLE**：services/keri-verifier/src/keriverifier/http_api.py（falcon，权威实现）
**BASE**：54e5d44d（G6 evidence）+ c595ce24（G6 storage-design）
**状态**：G7 前置事实已冻结（先 oracle，后 handler）

## H1 — POST /v1/events/verify request schema

```json
{
  "aid": "qbit-identifier",           // 可选；缺省取 event.i / event.pre
  "event": { ... KED ... },           // KERI 事件
  "signatures": [ { "raw": "hex", "index": 0 } ],
  "receipts": [ ... ]                 // witness receipts（当前语义占位）
}
```
- `aid` 缺失时从 event.i / event.pre 提取
- aid 必须 qb64（`_is_qb64`）否则 400 INVALID_AID

## H2 — verify 成功/失败响应

```text
成功（200）：
{
  "valid": true,
  "aid": "...", "seq": 0, "ilk": "icp",
  "event_digest": "...", "current_key_digest": "...",
  "next_commitment": "...", "keys": [...],
  "witness_state_digest": "...",
  "status": "ACTIVE",
  "verified_at": "2026-08-13T..."
}

KERIError（400）：
{
  "valid": false,
  "aid": "...",
  "reason": "CONTROL_FORKED | AUTH_SIGNATURE_INVALID | ...",   // stable code
  "detail": "<python str(exc)>",
  "status": "FORKED" if reason==CONTROL_FORKED else "DISPUTED",
  "verified_at": "..."
}

非 KERIError 异常（400，fail-closed）：
{
  "valid": false, "aid": "...",
  "reason": "AUTH_SIGNATURE_INVALID",     // 兜底稳定码
  "detail": "verification pipeline rejected event: ...",
  "status": "DISPUTED", "verified_at": "..."
}

INVALID_AID（400）：{"valid": false, "reason": "INVALID_AID", "aid": "..."}
INVALID_BODY（400）：{"valid": false, "reason": "INVALID_BODY"}
```

## H3 — GET /v1/aids/{aid}/state

```json
{
  "aid": "...",
  "status": "ACTIVE",
  "sequence": 2,
  "event_digest": "...",
  "current_key_digest": "...",
  "next_commitment": "...",
  "keys": [...],
  "witness_state_digest": "...",
  "recovery": false,
  "verification_source": "keri-verifier",
  "verified_at": "..."
}
```
- 来源：`store.chain(aid)[-1]`（first-seen 序最后 = CurrentTip）
- **不得**用 MAX(sn)（G5 architecture gate / G7-HG-1）
- `_status_for` 恒返回 ACTIVE（verified latest）

## H4 — unknown AID

```json
404: {"error": "AID_UNKNOWN", "aid": "..."}
```
INVALID_AID（非 qb64）→ 400 {"error":"INVALID_AID","aid":...}

## H5 — POST /v1/aids/{aid}/recover

```text
request：{event, signatures, receipts}（body）
- event.i/pre 必须 == path aid，否则 400 {"error":"AID_MISMATCH",...}
成功（200）：state JSON + "recovery": <bool> + "status": "ACTIVE" + verified_at
KERIError（400）：{"error":"RECOVERY_REJECTED","reason":"<stable>","detail":"..."}
INVALID_AID（400）：{"error":"INVALID_AID","aid":...}
INVALID_BODY（400）：{"error":"INVALID_BODY"}
```

## H6 — 内部异常 → HTTP 映射（稳定 contract）

```text
internal error          → API error code        → HTTP status
------------------------------------------------------------------
KERIError(reason)       → reason（stable code）  → 400
  CONTROL_FORKED        → "CONTROL_FORKED"      → 400
  AUTH_SIGNATURE_INVALID→ "AUTH_SIGNATURE_INVALID" → 400
  stale/recovery failure→ reason 字段           → 400
  AID_UNKNOWN           → "AID_UNKNOWN"         → 404（state 端点）
非 KERIError 异常       → "AUTH_SIGNATURE_INVALID"（兜底） → 400
malformed JSON body     → "INVALID_BODY"        → 400
非 qb64 aid             → "INVALID_AID"         → 400
```

**铁律**：HTTP 层稳定映射 internal → API code → status；**不暴露 Go error 文本**
作为 API contract（G8/G9 防内部改名导致接口漂移）。

## G7-HG-1（HTTP regression gate）

```text
ICP0 → IXN1 → IXN2 → IXN3 → Recovery ROT2
GET /state 必须：
  sn=2, ilk=rot, keys=recovery keys
历史 sn3 存在但 API 不得返回 sn3 为 current state
```

## 允许/禁止

```text
AUTHORIZED：Go HTTP server + 3 endpoints + Python-compatible schema +
  stable error mapping + DurableKELStore wiring + restart-safe +
  HTTP differential + malformed fail-closed + concurrent safety
NOT AUTHORIZED：production cutover / Python removal / delegated recovery /
  new API redesign / new auth / ControlState redesign
```
