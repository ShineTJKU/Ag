# Gateway V2 范围与交付物

## 1. In Scope

### 信任与授权

- SignedOperationEnvelope、canonical CBOR、ECDSA P-256 low-S。
- KERI control state 引用与 key-state sequence。
- AuthorityPermit、binding version、eligibility、capability epoch、trust、risk。
- 本地 nonce、幂等、过期、状态缓存和 fail-closed。

### 业务域

- OTA：Permit、Gate B/C、加密分发、A/B slot、attestation。
- Digital Key：在线 lease、离线 use-slot、双回执、reconcile。
- V2X：allocation/pseudonym、counter、candidate observations、trust feedback。
- Evidence：本地 hash chain、outbox、真实 anchor/settlement/transition 状态。

### 展示与运行

- AAOS 原生车机客户端与 Android Automotive Emulator。
- VHAL 标准车辆属性。
- Gateway Presentation Snapshot/Event、operation 时间线。
- Docker 开发/演示 profile、fresh-clone 验收、崩溃恢复。

## 2. Out of Scope

- 量产 HSM/TEE 采购与认证。
- 完整 AUTOSAR、真实 ECU 二进制和量产 CAN 拓扑。
- 真实蜂窝 PC5/RSU 网络。
- OEM 定制 AAOS 系统镜像和 Google Play 上架。
- 删除旧 Gateway、改变受控基线或提升能力状态；这些在 V2 验收后另建治理任务。
- 重写 keripy/KERI 协议实现。

## 3. 交付物结构

| ID | 交付物 | 负责人任务 | 完成条件 |
|----|--------|------------|----------|
| DEL-01 | Authority protocol Go module | TASK-013 | 契约/负向测试 PASS |
| DEL-02 | Gateway V2 service foundation | TASK-013 | journal/readiness/crash recovery PASS |
| DEL-03 | AuthorityPermit + KERI integration | TASK-014 | rotation/fork/stale/tamper PASS |
| DEL-04 | OTA domain engine | TASK-015 | 三 Gate + A/B + 攻击场景 PASS |
| DEL-05 | Digital Key engine | TASK-016 | online/offline/reconcile PASS |
| DEL-06 | V2X engine | TASK-017 | pseudonym/candidate/feedback PASS |
| DEL-07 | Evidence feedback integration | TASK-018 | 三域闭环到 transition PASS |
| DEL-08 | AAOS cockpit | TASK-019 | VHAL/UX/真实状态展示 PASS |
| DEL-09 | System acceptance package | TASK-020 | 独立审计 PASS |
| DEL-10 | Cutover recommendation | TASK-020 | ACCEPT/REJECT/BLOCKED 结论与证据 |

## 4. 环境分层

| 环境 | 用途 | 允许简化 | 禁止 |
|------|------|----------|------|
| Unit | 纯逻辑 | 内存依赖实现 | 把 mock 结果作为系统完成证据 |
| Contract | 服务契约 | 临时进程/测试数据库 | 绕过签名和状态机 |
| Demo | AAOS+Simulator+真实服务 | Simulator 替代 ECU | 默认 grant、假链回执、UI 推断 |
| Acceptance | 独立重放 | 本地 QBFT/开发基础设施 | 手工 SQL 改权威状态 |
| Production target | 未来部署约束 | 无 | 文件私钥、明文 HTTP、demo profile |

## 5. 变更控制

下列变化必须先更新 CR-004 或新增 CR：公共字段、状态机、authority writer/reader、SQLite schema、
外部依赖、mTLS/密钥边界、Evidence 格式、验收门禁、服务拓扑。
