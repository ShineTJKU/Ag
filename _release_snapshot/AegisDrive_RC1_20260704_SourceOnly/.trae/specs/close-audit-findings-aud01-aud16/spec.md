# AegisDrive 审计收口（AUD-01 ~ AUD-16）Spec

## Why

《AegisDrive 十方向代码缺漏审计_2026-07-03》报告了 16 项 OPEN / PARTIAL / PLANNED 问题。当前最危险的不是高并发（P4 已完成代码改造），而是脚本越权、legacy 数据模型、旧文档滞后和真实集成验证缺失。本 spec 把 AUD-01 ~ AUD-16 逐项处理，不允许把 PARTIAL 写成 PASS、不允许 legacy fallback 当最终设计、不允许源码守护测试当真实集成测试。

## What Changes

### 第一阶段：脚本越权收口（AUD-01）
- **BREAKING**: `scripts/_p0_promote_binding.py` 迁移到 `scripts/test_only/` 或 `scripts/deprecated/manual_recovery/`
- 文件头标注 TEST_ONLY / DANGEROUS / NOT_FOR_PRODUCTION
- 默认执行失败，除非显式设置 `DANGEROUS_ALLOW_DIRECT_SQL=1`
- CI/测试扫描规则：禁止 production/verification 脚本出现直接 UPDATE binding ACTIVE
- 输出 scripts 分类清单（production / verification / test_only / deprecated）

### 第二阶段：OTA legacy 数据模型退出（AUD-02 / AUD-03 / AUD-04）
- `Handlers.CreateAccessGrant` 主路径写 `ota_access_grants`，legacy `ota_key_grants` 仅 LEGACY_COMPAT dual-write
- `StartCampaign` access grant 创建以 `ota_access_grants` 为主
- `KeyGrantService.GetKeyGrant` 优先查 `ota_access_grants`，legacy fallback 标 LEGACY_COMPAT + warning
- legacy dual-write 失败不得静默，至少 audit/warning
- CEK wrap material 迁移到 `ota_key_wraps`（如仍从 legacy 取则标 PARTIAL）

### 第三阶段：Digital Key legacy 退出（AUD-05 / AUD-06 / AUD-07）
- `digitalkey-worker` 主路径迁移到 `digital_key_authorizations`
- `scanExpiredKeys` 扫 `digital_key_authorizations`，不扫 `ota_key_grants`
- `processRevocation` UPDATE `digital_key_authorizations`，不 UPDATE `ota_key_grants`
- Gateway profile 的 DIGITAL_KEY grant 来自 `digital_key_authorizations`
- `processReputationPenalty` 并发一致性复核（SELECT FOR UPDATE 或真实并发测试）

### 第四阶段：真实并发与失败恢复验证（AUD-08 / AUD-12 / AUD-13）
- V2X 多 worker 并发处理同一 entity_id 真实测试（score 不丢失、event_count 正确、Evidence 不重复）
- Telemetry 真实验证（revoked binding rejected、heartbeat dedup、retention cleanup、evidence-linked row 不删除）
- Anchor 多 worker 不重复 claim、PENDING_RECEIPT 不直接变 ANCHORED、receipt latency 统计
- 如只补测试计划未跑真实集成，标 PARTIAL

### 第五阶段：Command 诚实 PLANNED（AUD-09 / AUD-10 / AUD-11）
- 除非完整实现 create/poll/ack/timeout/retry/evidence 全链路，否则保持 PLANNED
- `worker.go` 继续写明 PLANNED
- `commandsPoll` 返回 PLANNED，不伪装 NO_COMMAND
- API 文档/最终报告/状态页不得写 Command PASS
- 守护测试继续保护 PLANNED 标注

### 第六阶段：容器交付收口（AUD-14）
- final compose 保持唯一正式交付入口
- demo/testbench profile 与 final profile 明确分离
- 镜像 tag 支持版本号/commit tag（latest 如无法替换标 PARTIAL）
- up/down/check 脚本默认不删 volumes；reset 显式确认；clean 默认 dry-run
- doctor 脚本检查 Gateway runtime volume / Besu nodekey / Cloud profile fingerprint / Redis/MySQL/Besu connectivity / worker health
- 输出 final services 清单 + demo/testbench services 清单

### 第七阶段：文档一致性修复（AUD-15 / AUD-16）
- 更新 `docs/architecture/high_concurrency_vehicle_cloud_design.md`
- 更新 `docs/audit/authorization_lifecycle_audit.md`（标 historical）
- 更新 `docs/reports/high_concurrency_refactor_validation.md`
- 新增/更新 final engineering closure report
- 文档状态写准：高并发代码 PASS / 真实容量压测 READY_FOR_LOADTEST / V2X PARTIAL / Telemetry PARTIAL / Digital Key PARTIAL / Command PLANNED
- 旧文档不得继续写已修复问题为当前 OPEN

### 第八阶段：总表输出
- 输出 AUD-01 ~ AUD-16 总表（原状态 / 修改动作 / 测试 / 最终状态 / 备注）

## Impact

- **Affected specs**: grant-id-contract-fix（grant 主路径迁移影响）、gateway-cloud-profile（profile 数据源迁移）
- **Affected code**:
  - `scripts/_p0_promote_binding.py` 及所有 scripts/
  - `apps/cloud-api-go/internal/http/handlers/ota*.go`（CreateAccessGrant / StartCampaign / GetKeyGrant）
  - `apps/cloud-api-go/internal/application/keygrantsvc/`
  - `apps/cloud-workers-go/internal/digitalkey/worker.go`
  - `apps/cloud-workers-go/internal/v2x/worker.go`（并发测试）
  - `apps/cloud-workers-go/internal/telemetry/worker.go`（集成测试）
  - `apps/cloud-workers-go/internal/anchor/worker.go`（receipt 验证）
  - `apps/cloud-workers-go/internal/command/worker.go`（PLANNED 守护）
  - `apps/vehicle-ingress-go/internal/ingress/server.go`（commandsPoll）
  - `infra/docker/docker-compose.aegisdrive-final.yml`
  - `infra/docker/` 下所有脚本
  - `docs/architecture/`、`docs/audit/`、`docs/reports/` 下文档

## ADDED Requirements

### Requirement: Scripts Classification & Direct SQL Guard
系统 SHALL 将所有 scripts 分类为 production / verification / test_only / deprecated，且 production/verification 脚本不得包含直接 UPDATE/INSERT 正式业务状态的 SQL。

#### Scenario: Direct SQL script in production path
- **WHEN** CI 扫描 production/verification 脚本
- **THEN** 发现 `UPDATE vehicle_gateway_bindings SET status='ACTIVE'` 等直接状态提升 SQL 时失败

#### Scenario: Direct SQL script execution
- **WHEN** 未设置 `DANGEROUS_ALLOW_DIRECT_SQL=1` 执行 test_only 脚本
- **THEN** 脚本默认拒绝执行并退出

### Requirement: OTA Access Grant New Table Primary Path
`CreateAccessGrant` SHALL 主路径写 `ota_access_grants` 表，legacy `ota_key_grants` 仅作为 LEGACY_COMPAT dual-write。

#### Scenario: CreateAccessGrant writes new table
- **WHEN** 调用 CreateAccessGrant
- **THEN** `ota_access_grants` 表有新行，返回值包含新表 grant_id

#### Scenario: Legacy dual-write failure audited
- **WHEN** legacy `ota_key_grants` dual-write 失败
- **THEN** 至少写 audit/warning，不静默吞掉

### Requirement: Digital Key Worker New Table Primary Path
`digitalkey-worker` SHALL 主路径操作 `digital_key_authorizations` 表，不依赖 `ota_key_grants`。

#### Scenario: Expired authorization processed
- **WHEN** `digital_key_authorizations` 中有 expired 行
- **THEN** worker 将其标记为 EXPIRED，不操作 `ota_key_grants`

### Requirement: Command Module Honest PLANNED
Command worker SHALL 保持 PLANNED 标注，除非完整实现 create/poll/ack/timeout/retry/evidence 全链路。

#### Scenario: commandsPoll returns PLANNED
- **WHEN** vehicle-ingress commandsPoll 被调用
- **THEN** 返回 PLANNED 状态，不伪装 NO_COMMAND

### Requirement: Docker Final Compose Single Entry
`infra/docker/docker-compose.aegisdrive-final.yml` SHALL 是唯一正式交付入口，demo/testbench 服务通过 profile 分离。

#### Scenario: Final compose config valid
- **WHEN** 执行 `docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --quiet`
- **THEN** 通过，无错误

### Requirement: Document Status Accuracy
所有文档 SHALL 反映代码真实状态，旧文档不得继续写已修复问题为当前 OPEN。

#### Scenario: High concurrency doc reflects code PASS
- **WHEN** 查看 high_concurrency_vehicle_cloud_design.md
- **THEN** 高并发代码改造标 PASS，真实容量压测标 READY_FOR_LOADTEST（未跑 100/500/1000 gateways）

## MODIFIED Requirements

### Requirement: GetKeyGrant Priority
`KeyGrantService.GetKeyGrant` SHALL 优先查 `ota_access_grants`，legacy `ota_key_grants` fallback 必须 LEGACY_COMPAT + warning + 日志。

### Requirement: Gateway Profile Digital Key Source
Gateway profile 的 DIGITAL_KEY grant SHALL 来自 `digital_key_authorizations`，revoked/expired authorization 不得出现在 active_grants。

## REMOVED Requirements

### Requirement: Direct SQL State Promotion in Production
**Reason**: 绕过 enrollment/governance outbox/链上 receipt/audit evidence，违反正式流程
**Migration**: 正式流程通过 enrollment API + governance outbox + anchor worker 实现状态提升；test_only 脚本仅用于手动恢复且默认拒绝执行
