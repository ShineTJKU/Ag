# RM2-01B G7 — Go KERI HTTP Compatibility + API Parity 证据

**日期**：2026-08-13
**STAGE**：G7（授权：Go HTTP server / 3 endpoints / Python-compatible schema / stable error mapping / DurableKELStore wiring）
**BRANCH**：feature/rm2-01b-keri-go
**BASE**：54e5d44d

## 1. 实现内容

```text
internal/keri/api.go        — VerifierAPI HTTP handler bundle
  POST /v1/events/verify     （H1/H2）
  GET  /v1/aids/{aid}/state  （H3/H4）
  POST /v1/aids/{aid}/recover（H5）
  stable error mapping       （H6：internal → API code → HTTP status）
  DurableKELStore wiring     （MySQL 持久化后端）
internal/keri/g7_http_integration_test.go — 8 项黑盒测试（real MySQL + httptest）
```

## 2. Oracle（G7-HTTP-ORACLE H1-H6 冻结）

```text
H1 verify request: {aid?, event, signatures[{raw,index}], receipts?}
H2 verify 成功 200 {valid:true, aid, seq, ilk, event_digest, current_key_digest,
   next_commitment, keys, witness_state_digest, status, verified_at}
   失败 400 {valid:false, aid, reason, detail, status, verified_at}
H3 /state: {aid, status, sequence, event_digest, current_key_digest,
   next_commitment, keys, witness_state_digest, recovery, verification_source, verified_at}
   —— 来自 CurrentTip（chain[-1]），绝不用 MAX(sn)（G7-HG-1）
H4 unknown AID: 404 {error:AID_UNKNOWN, aid}
H5 /recover: AID mismatch → 400 AID_MISMATCH；成功 200 + recovery flag
H6 稳定映射：
   CONTROL_FORKED → 400 reason=CONTROL_FORKED status=FORKED
   AUTH_SIGNATURE_INVALID → 400（含兜底）
   CONTROL_STALE → 400 reason=CONTROL_STALE
   RECOVERY_REJECTED → 400 reason=RECOVERY_REJECTED
   AID_UNKNOWN → 404（state）/ 400（verify）
   INVALID_BODY / INVALID_AID → 400
   **不暴露 Go error 文本作为 API contract**
```

## 3. 测试结果（真实 MySQL + httptest，8/8）

```text
H2 VerifyValidICP    200 valid:true ilk=icp seq=0 status=ACTIVE ✓
H6 BadSignature      400 AUTH_SIGNATURE_INVALID valid:false ✓
H4 UnknownAID        404 AID_UNKNOWN ✓
H2 MalformedBody     400 INVALID_BODY ✓
HG1 StateAfterRecovery /state 返回 sn=2（recovery 后 authoritative tip）✓
H5 RecoverAIDMismatch 400 AID_MISMATCH ✓
H6 Fork              400 CONTROL_FORKED status=FORKED ✓
H1 AidFromEvent      aid 从 event.i 提取 ✓
```

## 4. G7-HG-1（HTTP regression gate）

```text
ICP0 → IXN1 → IXN2 → IXN3 → Recovery ROT2
GET /state → sequence=2, status=ACTIVE（recovery keys）
历史 IXN3 保留（HistoryHas=true），但 API 不返回 sn3 ✓
```

## 5. 验证链（正式命令）

```text
go build ./...                        → EXIT 0
go vet ./internal/keri/...            → EXIT 0
gofmt -l internal/keri/               → 空
go test ./internal/keri/... -count=1  → ok（G1..G5 回归）
go test -tags=integration ./internal/keri/ -run "TestG6|TestG7" → ok（G6 10 + G7 8）
go test ./internal/controlstate/...   → ok
```

## 6. 提交

```text
G7 ORACLE FACTS = 9230ad5d
G7 IMPLEMENTATION = ba7f34dc（api.go，+420）
G7 TESTS        = baabf51a（HTTP integration，+297）
DIRECT PARENT   = 54e5d44d（G6 evidence）
并发任务卡 7 个保持 unstaged（零污染）
```

## 7. 边界声明

本阶段未实现：production cutover / Python removal / delegated recovery /
new API redesign / new auth mechanism / ControlState redesign。
G7 只做 Python API surface 的 Go 等价实现 + 稳定错误映射 + 黑盒 parity。

## 8. 验证证据边界

```text
G7-EVIDENCE.md → sealed in <evidence commit>
verify 文件如后续生成 → supplemental（git ls-files 无输出）
```
