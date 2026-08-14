# PRE-CPDL-KERI-02-RM1 完成报告

- 日期: 2026-08-15 02:35
- 分支: feature/rm2-01b-keri-go（HEAD=96d48063 基础上直接修复）
- 状态: **COMPLETE（VERDICT=PASS，§16 九项全满足）**
- 修复者: team-lead（RM1 子代理被迭代上限截断于 0 节；父代理完成实现）

## 0. R1 复现（RM1 子代理完成，真实 verifier 实证）

- 发端: `apps/cloud-api-go/internal/http/handlers/api_v2_projection.go:25-35/73-83`（扁平 relay）
- 收端: `apps/cloud-workers-go/internal/keri/api.go:111-121`（verifyRequest 需 event+signatures）
- 实证: 重建 HEAD verifier（:8600，sink wired）后 POST 扁平 payload → `400 AUTH_SIGNATURE_INVALID "malformed event: empty input"`
- E1 证据保留: `evidence/current/PRE-CPDL-KERI-02-E1/20260815-014702/`

## 1. 修复内容

| 文件 | 变更 |
|---|---|
| **packages/canonical/keriwire.go（新增）** | 共享 wire DTO：`KeriWireEnvelope{aid, event json.RawMessage, signatures []KeriSigWire{raw,index}, receipts, subject_id}` + `KeriSigWire`——两模块共享，杜绝契约漂移复现 |
| apps/cloud-workers-go/internal/keri/api.go | verifyRequest.Signatures 改用 `canonical.KeriSigWire`；sigWire 保留为 alias（recoverRequest 兼容） |
| apps/cloud-api-go/internal/http/handlers/api_v2_projection.go | controlEventsBody 演进为完整 envelope（event + signatures + receipts + subject_id）；**legacy 扁平字段显式 400 KERI_EVENT_MATERIAL_REQUIRED**；**subject_id==aid 强制（无可信映射 → SUBJECT_AID_MISMATCH）**；relay 发送 canonical.KeriWireEnvelope；响应诚实传播 |

## 2. Wire contract 修复（before/after）

### Before（R1 缺陷）
```json
{"aid":"...","sequence_number":5,"event_digest":"0x...","ilk":"rot","keys":[...],"next_commitment":[...],"key_digest":"0x...","subject_id":"..."}
```

### After（RM1）
```json
{"aid":"...","event":"<原始 KERI event JSON>","signatures":[{"raw":"0x...","index":0}],"receipts":[],"subject_id":"<== aid 或省略>"}
```

## 3. 验收（RM1 判定，§16）

| §16 条件 | 结果 | 证据 |
|---|---|---|
| 1. 共享兼容真实契约 | ✅ | canonical.KeriWireEnvelope + transport 契约测试（mock 校验 relay 形状） |
| 2. 真实 inception 全链 | ✅ | E1 K1 PASS（真实 verifier HEAD 二进制） |
| 3. 真实 rotation 全链 | ✅ | E1 K2 PASS |
| 4. invalid signature 拒绝+零 mutation | ✅ | RM-K3 + E1 K5 PASS |
| 5. 旧扁平不能制造 trusted state | ✅ | RM-K4 + legacy 400 测试 PASS |
| 6. verifier 宕机 fail-closed | ✅ | RM-K5（503，零 mutation） |
| 7. 无 Cloud API trusted 直写 | ✅ | grep：api_v2_projection.go 无 INSERT control_events/projection、无 verified=1 |
| 8. build/vet/集成 | ✅ | 双模块 build/vet 0；handlers 5 测试集 + audit PASS |
| 9. 无未解决 subject/AID 歧义 | ✅ | subject_id==aid 强制 + SUBJECT_AID_MISMATCH 测试 |

**VERDICT = PASS**（R1 修复）

## 4. 测试清单（全部 PASS）

```
go build ./...（cloud-api + cloud-workers + canonical）   → EXIT=0
go vet ./internal/http/handlers/ + ./internal/keri/       → EXIT=0
go test -p 1 -tags=integration -count=1 -run TestV2KeriAuthority
  → 5/5（envelope 契约 + legacy 400 + subject 绑定 + fail-closed）
go test ... TestV2SecurityBoundary  → 5/5
go test ... TestAPIV2Projection    → PASS（fake verifier 解析新 envelope）
go test ... TestRBACPermission     → 4/4
go test ... TestRM1RealE2E         → 4/4（RM-K1/K3/K4/K5）
go test ... TestAuditActor         → PASS
```

## 5. 遗留（诚实声明，不属于 RM1 范围）

- **E1 K3/K4 仍失败**（test-harness 字段 bug：`sequence` vs `seq`；K3 tip replay 引擎 fail-closed 语义）——**属 E1 验收 harness 清理**（RM1 §17 明确禁止修），将由 E1-R2 独立验收处理
- E1 K1-K11 中 K1/K2/K5-K11 + 失败注入 3/3 已 PASS（修复后 HEAD verifier 上）
- RM1 证明 R1 已修复；**E1 PASS 由独立验收重跑**（E1-R2）

## 6. 证据位置

- evidence/current/PRE-CPDL-KERI-02-RM1/20260815-023524/（commands.txt + build_output.txt + 本报告）
- E1 原始 FAIL 证据未覆盖
