# TASK: PRE-CPDL-KERI-02-RM1 Cloud API ↔ KERI Verifier Wire Contract Repair

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户任务书 RM1，2026-08-15；E1 FAIL 后收紧） |
| implementation_status | COMPLETE（team-lead 完成，2026-08-15） |
| validation_status | **PASS（§16 九项全满足，VERDICT=PASS）** |
| integration_status | PASS（真实 verifier E2E RM-K1/K3/K4/K5 + E1 K1/K2/K5-K11 on HEAD verifier） |
| acceptance_status | **R1 修复确认；E1 PASS 待独立验收（E1-R2）** |

## 来源缺陷

- PRE-CPDL-KERI-02-E1 VERDICT = **FAIL**
- DEFECT ID = **KERI-R1**，SEVERITY = MAJOR
- E1 证据（保留，不可覆盖）：`evidence/current/PRE-CPDL-KERI-02-E1/20260815-014702/`

## BASE

- HEAD = `96d48063`（工作树干净，已核）

## ⛔ 禁止启动

- CPDL / TASK-05 OPERATION-LIFECYCLE / frontend / Case-Risk

## 0. 缺陷复现（必须先重新确认）

仓库事实（E1 报告）：
- Cloud API relay 发扁平结构（api_v2_projection.go:73-83）：`{aid, sequence_number, event_digest, previous_event_digest, ilk, keys, next_commitment, key_digest, subject_id}`
- 真实 verifier 契约（workers/internal/keri/api.go:111-121）：`{aid, event, signatures, receipts, subject_id}`
- 实证：`400 AUTH_SIGNATURE_INVALID "malformed event: empty input"`

**改代码前**：①重读两端契约 ②用真实 verifier 复现 R1 一次 ③记录 FILE:LINE + 响应 ④若仓库事实与此描述不符 → STOP 并报告。

## 1. 设计不变量

```text
authenticated control ingress
    ↓
complete KERI verification envelope
    ↓
Cloud API relay
    ↓
real keri-verifier
    ↓
KERI 解析/SAID/签名/阈值/序列/prior/next-commitment/fork/recovery
    ↓
durable KEL commit
    ↓
VerifiedControlStateSink
    ↓
derived control state
    ↓
derived governance projection
```

**Cloud API 禁止**：从可信标量字段重构 KERI event / 计算验证真值 / 制造签名 / 设 verified=1 / 直写 trusted control state。

## 2. 第一决策：定义唯一 canonical wire DTO

- 审计现有 verifier request struct
- **禁止维护两个手工重复的不兼容 JSON struct**
- 首选：模块边界允许则复用共享 wire-contract 表示
- canonical 语义字段：`aid / event / signatures / receipts / subject_id`
- 若模块边界阻止共享 Go 类型：只复制 transport DTO + 加契约测试证明 Cloud API 编码被 keri-verifier 接受 + 文档说明为何无法共享

## 3. Cloud API 输入契约

- `POST /api/v2/control/events` body 演进为 `{aid, event, signatures, receipts, subject_id}`
- **禁止同时接受旧扁平 + 新 envelope 然后静默选一个**（保留歧义权威语义）
- 旧扁平请求 → 显式 `400 CONTRACT_INVALID / KERI_EVENT_MATERIAL_REQUIRED`
- 若确有生产调用方需要兼容：先定位真实 caller FILE:LINE；定义显式版本化兼容路径；**兼容路径禁止发明签名/事件字节**；材料缺失 → fail-closed

## 4. 保留事件字节 / canonical 形式（关键）

- **禁止把入站事件解析成泛型 map 再 re-marshal**（除非 KERI 引擎契约明确保证等价序列化）
- 审计：json.RawMessage / event canonicalization / Serder/SAID 输入 / 字段顺序
- relay 不得改变密码学相关序列化
- 测试：入站 event bytes → relay → verifier 收到可接受事件材料 → SAID 验证成功

## 5. 签名传输

- 审计 verifier sigWire（Raw/Index）
- Cloud API 必须保留签名材料 + index + verifier 所需 derivation/code 元数据
- 禁止把签名对象降级为裸字符串（若 verifier 要 indexed）
- 负例：missing signatures / malformed / wrong index / valid event + wrong key → 全部 fail-closed

## 6. 回执传输

- verifier 当前支持 receipts 则保留；**禁止虚构空 witness receipts**
- receipts 对当前事件类型可选 → 显式保留契约
- RM1 不发明新 witness 语义

## 7. AID 与 subject 绑定

- **不假设 subject_id == aid；不信任 body.subject_id**
- 审计 KERI-02 引入/使用的 AID↔subject 映射机制
- 投影成功前：verifier 返回/派生的 AID 必须与期望 AID 一致；subject 绑定用现有可信映射；caller 提供的 subject_id 不足以把 AID 重新绑定到其它 vehicle
- 负测试：AID-A 有效事件 + subject_id 属于 AID-B → fail-closed + 零 trusted projection mutation
- 仓库无可信映射机制 → 该子要求 **BLOCKED**（不在本任务发明映射真值）

## 8. Relay 响应契约

- verifier reject → Cloud API reject，无 control state mutation
- verifier unavailable → 503/BLOCKED-equivalent，无乐观成功
- verifier valid → 仅当 verifier 报告成功验证/应用才返回成功
- 禁止把任意 verifier error 转成 200 accepted
- 保留/归一 reason_code / status / AID / sequence（仅当真实来自 verifier）

## 9. 生产 sink 断言（真实有效事件后）

```text
kel_events / kel_current_state（先）
    ↓ 顺序断言：KEL commit BEFORE trusted derived state
control_events / control_states
    ↓
governance_subject_projection
```

- 只读 grep 断言：api_v2_projection.go 无独立 trusted INSERT 路径

## 10. 更新掩盖 R1 的 mock 测试

- **禁止仅更新 mock 接受新 DTO 就算完**
- 必测：A. transport 契约单测（strict verifier 验证 schema）B. **真实 verifier 集成测试（强制）** C. 不兼容 legacy body → 400 + 零 trusted mutation D. 缺 event → reject E. 缺 signatures → reject F. verifier 不可用 → fail-closed

## 11. RM1 真实最小 E2E（RM-K1..K5）

- RM-K1 REAL VALID INCEPTION（Cloud API → real verifier → KEL → control → projection）
- RM-K2 REAL VALID ROTATION（sequence 正确推进）
- RM-K3 INVALID SIGNATURE（拒绝 + 零 trusted mutation）
- RM-K4 LEGACY FLATTENED BODY（虚假验证前拒绝）
- RM-K5 VERIFIER UNAVAILABLE（fail-closed + 零 trusted mutation）

## 12. Migration 策略

- HTTP 契约变不变 DB migration 无关；仅持久化结构真变才加
- 不改历史 migration；需要则用当前整合 HEAD 之后的下一个空闲版本（**注意 up99=RBAC、up100=AUDIT 已占用，不重号**）

## 13. 共享 test DB 纪律

- real-DB 串行；跑前确认无 sibling worktree go test 进程；不并发 resetSchema；不在其它套件活跃时 DROP/recreate
- DB 污染失败 → 诊断一次 → 干净恢复 → 不反复重跑到绿
- TEST-INFRA 问题单独记录，不算 RM1 产品缺陷

## 14. 正式验证

```text
cloud-api:   go build ./... && go vet ./...
cloud-workers: go build ./... && go vet ./...
RM1 wire-contract 测试 / 真实 verifier E2E / KERI-02 authority 测试 /
SEC-01 boundary / RBAC 相关回归 / 受影响 handler 全量集成套件
-count=1；禁止 hermes-verify-* 脚本
```

## 15. 证据

```
evidence/current/PRE-CPDL-KERI-02-RM1/<ts>/
  reproduction-before.md / wire-contract-before.md / wire-contract-after.md /
  real-fixtures-manifest.json / rm1-e2e-results.md / db-before-after.md /
  commands.txt / final-report.md
```

**禁止覆盖 E1 FAIL 证据。**

## 16. PASS / FAIL / BLOCKED

PASS 仅当：
1. Cloud API 与 verifier 共享兼容真实契约
2. 真实 inception 全链通过
3. 真实 rotation 通过
4. invalid signature 拒绝 + 零 trusted mutation
5. 旧扁平 payload 无法制造 trusted state
6. verifier 宕机 fail-closed
7. Cloud API 无 trusted 直写残留
8. build/vet/integration PASS
9. 无未解决 subject/AID 权威歧义（影响测试路径）

## 17. 范围规则（关键）

- **RM1 只修生产 R1**；不修 E1 K3/K4/K11 harness 问题（除非严格必要）
- **RM1 PASS ≠ E1 PASS**：禁止自我宣布 E1 PASS；RM1 后 STOP；独立验收重跑 PRE-CPDL-KERI-02-E1（K1-K11，不许拼接）

## 用户额外盯住点

**禁止 RM Agent 选择"Cloud API 根据 sequence_number/keys/... 自己重构 event JSON"作为修复**——KERI 的 SAID/序列化/签名验证依赖真正事件材料；正确方向=入口就传完整 KERI verification envelope。
