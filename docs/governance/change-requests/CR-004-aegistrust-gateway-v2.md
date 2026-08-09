# CR-004 AegisTrust Gateway V2 重建

| 字段 | 值 |
|------|-----|
| 状态 | AUTHORIZED |
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED（仅指变更授权） |
| integration_commit | c9b27930d41352d1c859d29503c385b33ae9b95d |
| 提交人 | Codex 规划 Agent（依据 2026-08-09 用户指令） |
| 授权日期 | 2026-08-09 |
| 授权依据 | Product Owner 明确委托规划/收敛 Agent 按既定项目路径自行规划并授权 |
| 关联能力 | gateway-runtime / ota / digital-key / v2x / evidence-chain / console |

## 1. 变更原因

现有 C++ Gateway 形成于 AegisTrust RM2 权威模型冻结之前，无法完整表达
Continuous Control、TypedAuthorization、CapabilityEpoch、三阶段 OTA Gate、
Settlement→Transition→Next Authorization，以及 AAOS 车机只读展示契约。

本 CR 新建并行的 AegisTrust Gateway V2。旧 Gateway 在 V2 系统验收前仅作为
兼容实现保留，不作为 V2 的权威实现来源。

## 2. 当前问题

1. Gateway 存在两份实现目录，核心文件已经发生漂移；迁移清理任务尚未完成。
2. 当前 Gateway 存在开发默认 ACTIVE profile/grant，不能满足 fail-closed 要求。
3. 多组关键 HTTP 路由没有统一的 SignedOperationEnvelope 入站边界。
4. Cloud profile 不是版本化、签名、可离线验证的 Authority Permit。
5. AegisTrust AuthorityRuntime 位于 Cloud API `internal` 包，Gateway 无法复用稳定协议。
6. 当前 `key_state_sequence` 与 `capability_epoch` 尚未完整进入授权解析路径。
7. 缺少统一 operation_id 下的授权、执行、证据、锚定、结算、状态迁移展示视图。

证据锚点：

- `docs/project-history/RM2-00B_authority_model_protocol_state_machines.md`
- `docs/project-history/RM2-ADR-001_capability_epoch_and_keri.md`
- `apps/cloud-api-go/internal/authorityruntime/runtime.go`
- `cockpit-runtime/gateway-cpp/src/cloud_profile_client.cpp`
- `cockpit-runtime/gateway-cpp/src/gateway_api_routes.cpp`

## 3. 受影响范围

- 公共协议：新增 Gateway V2 API、Authority Permit、Presentation Snapshot/Event。
- 数据模型：新增 Gateway 本地 operation journal、nonce、permit、offline DK slot 状态。
- 状态机：采用 RM2 16 态 Operation 状态机及 OTA/DK/V2X 子状态机。
- Provider Contract：新增 Authority Client、KERI Client、Vehicle Adapter、Evidence Outbox。
- 网络拓扑：新增 `aegistrust-gateway-go` 服务；AAOS 仅访问 Gateway 展示/操作入口。
- 安全边界：所有业务入口必须使用 SignedOperationEnvelope；无默认 ALLOW/fallback。
- 构建配置：新增 Go 服务与纯 Go SQLite 驱动，用于车端事务与离线状态。
- 验收：新增 OTA、DK、V2X、Evidence/Settlement、AAOS 展示端到端门禁。

## 4. 不受影响范围

- 不修改 `docs/baseline/**`，除非本 CR 获得 AUTHORIZED 后另行治理提交。
- 不修改历史证据与已完成任务。
- 不在本 CR 中实现 AUTOSAR、真实 ECU 二进制、真实 PC5 或量产 HSM。
- Besu 仍只保存可信摘要/终局回执，不作为普通遥测数据库。
- Cloud AuthorityRuntime 仍是治理权威；Gateway 不复制 Cloud SQL 权威表。

## 5. 设计决策

采用 `apps/aegistrust-gateway-go/` 新服务，以并行替换方式实施：

1. `packages/authorityprotocol/`：稳定公共协议，不暴露 Cloud `internal` 实现。
2. Cloud `AuthorizeTyped` 产生短时、签名、绑定 operation_id 的 Authority Permit。
3. Gateway 验证 SignedOperationEnvelope 与 Authority Permit，再执行本地 Gate B/C。
4. Gateway 的车辆上下文来自 Vehicle Adapter；AAOS/VHAL/Simulator 只能提供输入和执行结果。
5. Gateway 使用本地事务日志保持 nonce、operation、permit、offline slot、outbox 状态。
6. Evidence 先本地持久化再异步上传；上传失败不改写业务事实。
7. 所有 UI 状态来自 Gateway Presentation Projection，UI 不推断成功或链上终局。
8. 任何依赖缺失、状态过期、epoch 不一致、签名失败均 BLOCKED/DENY/FREEZE。

否决方案：

- 继续扩展旧 C++ 单文件路由：无法消除双实现漂移和协议分裂。
- 在 Gateway 内复制 Cloud SQL 权威状态：形成双权威，违反 RM2 Authority Model。
- AAOS 直接调用 Cloud/Simulator：会绕过 Gateway 最终车端执行门禁。

详细设计见 `docs/architecture/aegistrust_gateway_v2_design.md`。

项目控制与追溯见 `docs/project-management/gateway-v2/README.md`。

## 6. 公共接口变化

新增 `/api/v2/gateway/*`：

- `POST /operations`
- `GET /operations/{operation_id}`
- `POST /operations/{operation_id}/accept`
- `POST /operations/{operation_id}/execute`
- `GET /presentation/snapshot`
- `GET /presentation/events`
- `GET /health/live`
- `GET /health/ready`

旧 `/gateway/*` 与 `/api/v1/gateway/*` 不自动映射到 V2 写接口。兼容期只能通过
显式、默认关闭的 legacy adapter 转换为 SignedOperationEnvelope。

## 7. 状态机变化

Gateway Operation 采用：

```text
RECEIVED → AUTHORIZING → AUTHORIZED | DENIED | BLOCKED | FROZEN
AUTHORIZED → ACCEPT_RECHECK → ACCEPTED | DENIED | BLOCKED
ACCEPTED → EXECUTING → EXECUTED | FAILED
EXECUTED → EVIDENCED → UPLOAD_PENDING → UPLOADED
UPLOADED → ANCHOR_PENDING → ANCHORED
ANCHORED → SETTLEMENT_PENDING → SETTLED
SETTLED → TRANSITION_PENDING → TRANSITIONED → COMPLETED
```

OTA 在首次不可逆步骤前必须再执行 Gate C；CapabilityEpoch、binding version、
KERI key-state sequence 任一变化均拒绝旧 Permit。

## 8. 失败语义

- 输入无签名/签名错误/nonce replay：DENY。
- KERI fork/dispute：FREEZE。
- Authority/KERI/本地状态库不可用：BLOCKED。
- Permit 过期、epoch/key sequence/binding version 不匹配：DENY。
- Vehicle Adapter 不可用：FAILED 或 BLOCKED，不伪造执行成功。
- Evidence/anchor/settlement 未完成：保留真实中间态，不显示 COMPLETED。
- 所有失败先落本地 operation journal 和 evidence outbox。

## 9. 实现文件范围

```text
packages/authorityprotocol/**
apps/aegistrust-gateway-go/**
apps/cloud-api-go/internal/authorityruntime/**
apps/cloud-api-go/internal/http/handlers/gateway_v2*.go
apps/cloud-api-go/internal/http/router.go
services/keri-verifier/**（仅稳定 API 对接）
infra/docker/**（仅 Gateway V2 服务接线）
scripts/verification/aegistrust_gateway_v2/**
tests/contracts/gateway_v2/**
evidence/current/TASK-013-*/** ... TASK-020-*/**
```

每个实现任务只能修改自身任务包列出的子集。

## 10. 测试要求

- 单元：canonical envelope、permit、nonce、状态机、journal、各 domain gate。
- 契约：Cloud Authority ↔ Gateway、Gateway ↔ Vehicle Adapter、Gateway ↔ AAOS。
- 负向：签名、high-S、replay、stale seq/epoch、binding clone、permit revoke、假 receipt。
- E2E：OTA/DK/V2X 三域均走 operation→authorization→execution→evidence→anchor→settlement→transition。
- 宕机恢复：Gate/执行/evidence/transition 各 ACK 点重启不得重复执行。

## 11. 证据要求

每个任务归档到 `evidence/current/<TASK-ID>/<timestamp>/`，包含命令、输出、退出码、
环境、changed-paths、运行期 DB/operation 快照、负向测试、manifest.sha256。

## 12. 回滚方案

V2 在最终切换前使用独立端口、独立本地状态目录和独立 compose profile。回滚仅停止
V2 服务并恢复流量选择，不删除 V2 operation/evidence。V2 已执行的车辆事实不得回写为未执行。

## 13. 授权状态

AUTHORIZED。CR 中的公共协议、数据模型、状态机、Provider、拓扑、安全边界和依赖方向
获得实施授权，但不构成实现、验证或验收完成。

执行约束：

1. 只释放 TASK-013；TASK-014..020 继续等待前一任务 ACCEPTED。
2. SQLite 固定为 `modernc.org/sqlite v1.46.1`，同时保持仓库 Go 1.24 基线；必须使用
   该版本声明的匹配 `modernc.org/libc`，不得自动漂移。
3. TASK-013 不引入 SQLCipher。秘密不得写入 SQLite；数据库使用最小文件权限和主机磁盘保护。
4. OQ-02/OQ-03 在 TASK-014 前关闭，OQ-04 在 TASK-019 前关闭，OQ-06 在 TASK-020 审计后另行决策。
5. 任何新增边界或依赖变化必须回到 CR 流程。

授权记录：`docs/project-management/gateway-v2/AUTHORIZATION_RECORD.md`。

授权人：Codex 规划/收敛 Agent（Product Owner 明确委托）

授权日期：2026-08-09
