# ADR-011 — RM2-01B KERI 验证核心 Go 替换（消除生产 Python 运行时）

状态: **ACCEPTED**（用户拍板 2026-08-13，9 条决策冻结）
日期: 2026-08-13

## 背景

生产链存在唯一 Python 运行时组件 `services/keri-verifier`（keripy 1.3.6，
独立容器，端口 8600），承担 KERI 控制事件验证并产出 VERIFIED 控制事实。
WS3 边界（生产安全路径 Python-free）因该组件未完全达成。目标是以 Go 实现
KERI 验证核心，使生产运行时对 Python/KERIpy 依赖归零。

## 决策（冻结）

```text
D-1 = A+（internal/keri Go 核心库 + 极薄 Go HTTP service，100% 兼容
      /v1/events/verify、/v1/aids/{aid}/state、/v1/aids/{aid}/recover）
      —— controlstate/verifier_client.go 第一阶段基本不动；Python 容器可被
      Go 容器直接替换。A+ → B（库内嵌去 HTTP）留作未来部署优化，不是协议迁移。
D-2 = YES，oracle 固定为 keripy 1.3.6（migration oracle + test-vector generator）；
      不追最新 KERIpy，golden vector 不随上游漂移
D-3 = YES，但仅存在于 compatibility gate（迁移阶段）；生产 cutover 前 KEL
      authoritative state 必须收敛到单一持久化模型（MySQL controlstate/sql_store.go）
D-4 = YES，但收紧定义：crypto/ed25519 负责 Ed25519 数学验证；zeebo/blake3 负责
      Blake3-256；自研的是受限 CESR compatibility layer —— CESR/qb64 material
      decoding、derivation-code dispatch、indexed-signature metadata、
      threshold evaluation、SAID canonicalization。不自造密码算法。
      E = Blake3-256 self-addressing digest；Text-domain CESR 44 个 Base64 字符
      含 derivation code E。
D-5 = 项目名 = AegisDrive KERI Verification Profile v1，NOT full KERI implementation。
      第一阶段只实现生产真正需要的 icp/rot/ixn + controller indexed signatures
      + witness receipts + recovery/fork rules + SAID。
D-6 = 未实现的 CESR/KERI 语义必须 fail-closed 返回 UNSUPPORTED_*，绝不静默兼容
D-7 = 差分测试（differential test）是硬门槛（G7）：相同 input corpus 同时送
      keripy 1.3.6 verifier 和 Go verifier，对比 accept/reject + reason code +
      AID + sn + current digest + keys + next commitments + thresholds +
      witnesses + fork/recovery classification；只比 HTTP 200/400 不够
D-8 = 生产 Python 的定义 = 生产 request path 上的运行时依赖；测试/科研复现环境
      保留 keripy 1.3.6 是允许且应该的。消灭的是生产运行时依赖，不是语言纯洁性
D-9 = Go KEL state 必须收敛到单一 authoritative persistence（MySQL）后才 cutover；
      不得形成 Go verifier memory KEL 与 MySQL ControlState 双事实来源
```

## KERI 验证语义补充（工程铁律）

```text
1. indexed signature ≠ 简单解 base64 后 ed25519.Verify()。
   规范区分 controller-indexed / witness-indexed；索引可能一或两个。
   rotation 的 controller signature 同时涉及当前 signing-key list 与上一
   establishment event 的 prior-next key digest list。
2. rotation 验收：同时满足当前 signing threshold 与 prior-next rotation
   threshold；验证暴露 key 匹配上一轮 n 中的 digest commitment。
3. Tholder：kt/nt 允许 fractional weighted threshold。
   当前 AegisDrive 只用整数阈值 → weighted threshold = NOT_IMPLEMENTED /
   fail-closed；单独 RM2-01C 补齐。看到 "kt":"2" 能跑 ≠ Tholder port 完成。
4. Witness receipt 拆两概念：receipt serialization 与 witness settlement
   verification。状态机保留 effectiveWitnesses / witnessThreshold 历史状态
   （witness set/threshold 可在 rotation 中改变），不只检查 receipt 签名有效。
5. Golden vectors 覆盖：icp-valid、rot-valid、ixn-valid、wrong-SAID、
   wrong-prior、sequence-gap、duplicate-same-event、same-seq-different-SAID
   fork、next-commitment mismatch、signature bad、signature index OOB、
   threshold insufficient、witness insufficient、recovery valid、
   recovery invalid；rotation 必须有"current kt 满足但 prior-next threshold
   不满足"向量（防 pre-rotation security 破坏）。
```

## 路线（冻结，Gate 门禁）

```text
G0 specification/oracle freeze（本 ADR）
G1 Go primitives（qb64/derivation dispatch/blake3 digest/ed25519 wrapper）
G2 Serder/SAID（KERI JSON 事件解析 + SAID canonicalization）
G3 signature + threshold（indexed sigs、controller/witness、integer kt/nt）
G4 KEL transition engine（seq/prior/next-commitment/fork/recovery 状态机）
G5 witness/fork/recovery（effectiveWitnesses/witnessThreshold 历史）
G6 HTTP compatibility（薄 Go service，3 端点等价）
G7 differential test（硬门槛：keripy vs Go 全字段对比）
G8 production shadow（双跑验证）
G9 Go cutover（生产切 Go）
G10 delete production Python（compose 移除 keri-verifier；测试/科研保留 keripy）
```

## 理由

- 用户拍板 A+：既满足"消除生产 Python"硬目标，又让 KERI 验证逻辑成为可复用
  Go 库，为未来内嵌（A+ → B）预留路径，符合"先小步验证再扩展"纪律。
- oracle 固定 keripy 1.3.6：reference implementation 定位合理，但版本锁定防漂移。
- 受限 Profile 命名：避免"完整 KERI 实现"的过度宣称；未实现语义 fail-closed。
- 差分测试硬门槛：防写出"只验证 Ed25519+seq+prior 的简化器却命名成 KERI verifier"
  的安全漏洞与科研表述风险。

## 后果

正面：
- 生产运行时 Python 依赖归零（WS3 边界达成）
- KERI 验证核心成为 Go 库，可复用/可审计/可测试
- golden vectors + 差分测试提供强回归保护

负面：
- 自研受限 CESR layer 有协议细节风险 → 由 golden vectors + 差分测试兜底
- 形态 A+ 保留薄 HTTP 服务 → 未来 A+ → B 需要额外部署优化波次
- weighted threshold 未实现（fail-closed）→ RM2-01C 单独补齐
