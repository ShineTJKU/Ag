# FIX-V292-SEC-02 final report — GAP-1 遮蔽修复（未认证 binding/key 生命周期状态）

- 角色：backend-dev（实现 · 安全整改卡）
- 看板卡：t_97412f74
- 治理批准：evidence/v29/governance-preapprovals.md A10（supervisor 2026-08-09 已登记，PUBLIC CONTRACT CHANGE=是）
- 审计来源：audit-FIX-V292-SEC-01（t_1feff114，done）audit-report.md GAP-1（MAJOR·证据/安全边界准确性）
- BASE COMMIT：53474dc（HEAD 于卡下发时）；实际提交时 HEAD = b6ade6c（并发 FIX-V292-TOOLS-02 卡，chain/tools 范围，与本卡路径无重叠）
- 结论：**FINAL STATUS = PASS**（方式 b：对 !profileAuthorized 完全遮蔽，代码与「不暴露 binding/keys 是否 ACTIVE」声明一致，GAP-1 消除）

## 0. 核对起点声明
- 开工先读：audit-FIX-V292-SEC-01 audit-report.md（GAP-1 定义 + 消除三选一）、governance-preapprovals.md A10、kanban 卡 body。
- 授权状态：本卡 body 明示含开发授权字样（消除 GAP-1 的安全整改，方式 b 已由安全架构裁决），已获 A10 治理批准，允许编码。
- 改动全部落在卡内 ALLOWED PATHS：apps/cloud-api-go/internal/http/handlers/vehicle.go（遮蔽逻辑）、
  apps/cloud-api-go/internal/http/handlers/fix_v292_sec02_gate_test.go（新增守卫测试）、evidence/v29/v292-fix-sec-02/<ts>/。

## 1. 缺口（复现，修前）
audit-FIX-V292-SEC-01 复现：final-report §2 声称未认证响应「不暴露 binding/keys 是否 ACTIVE」，
但代码 response.Success 无条件序列化 binding_status/identity_status/key_identity_status/bind_tx_hash/
bind_block_number，未认证响应确实返回 binding_status=ACTIVE、identity_status=ACTIVE、
key_identity_status=ACTIVE（见 baseline live probe live-unauth-body-baseline-before-fix.json 与本卡实测）。
=> 报告过誉，安全边界声明失真，阻断 clean PASS。

## 2. 整改实现（方式 b，安全架构裁决）
在 GetGatewayProfile 对 !profileAuthorized（未认证或跨 gateway）响应遮蔽 binding 生命周期状态与链上绑定元数据：
- 将 response.Success 改为先构建 `resp` map，仅当 `if profileAuthorized` 时写入以下 5 个敏感字段：
  binding_status / identity_status / key_identity_status / bind_tx_hash / bind_block_number。
- 未认证 / 非本 gateway 调用者响应中这 5 个字段**完全不存在**（最强遮蔽），ACTIVE 状态永远无法泄漏。
- 公开元数据保留：public_key / public_key_fingerprint / key_algorithm / software_version / vehicle_id /
  gateway_id / profile_version / last_profile_sync_source / authorization_status / active_grants（空数组）。
- NEW-GAP-D 已闭合的 active_grants 剥离不回退：grants 仍初始化为非 nil 空切片 + authorization_status=AUTH_REQUIRED。
- 认证路径（profileAuthorized=true）返回完整 profile（含 5 个敏感字段 + 活动 grants），语义不回退；grant 查询逻辑未动。

## 3. 正式测试命令（可重跑，输出留档到 evidence 七件套）
| 命令 | 结果 |
|---|---|
| go build ./... | exit 0 |
| go test ./internal/http/... -count=1 | exit 0（handlers ok, middleware ok, response ok）|
| go test ./internal/http/handlers/ -run TestFIXV292SEC02 -v | 3/3 PASS（CommonMetadata / SensitiveFieldsGated / ActiveGrantsPreserved）|
| go test ./internal/http/handlers/ -run TestFIXV292SEC01 -v | 3/3 PASS（SEC-01 守卫回归不破）|
| go test ./internal/http/middleware/ -run TestFIXV292SEC01 -v | 3/3 PASS（auth 框架回归不破，含 fail-closed 401）|
| go vet ./internal/http/handlers/ | exit 0 |
| gofmt -l vehicle.go fix_v292_sec02_gate_test.go | 空（gofmt 干净）|

新增测试 handlers/fix_v292_sec02_gate_test.go（源码守卫，无需 DB，默认 go test）：
- TestFIXV292SEC02_CommonMetadataEmittedUnconditionally：公开元数据无条件在 resp map 中。
- TestFIXV292SEC02_SensitiveLifecycleFieldsGatedOnProofOfPossession：5 个敏感字段不在无条件 map literal，
  且仅在 if profileAuthorized 守卫内对 resp 赋值（赋值位置在响应序列化前）。
- TestFIXV292SEC02_ActiveGrantsStrippingPreserved：NEW-GAP-D 剥离不回退（非 nil 空切片 + AUTH_REQUIRED）。

## 4. 真机验证（重建并重启 cloud-api 运行修复后代码；任务 QA 门禁要求）
在共享生产栈（docker，project=docker，compose=infra/docker/docker-compose.aegisdrive-final.yml）rebuild+restart cloud-api。
- PROBE 1（未认证，无签名头）：HTTP 200；active_grants=[]；authorization_status=AUTH_REQUIRED；
  **响应中不存在** binding_status / identity_status / key_identity_status / bind_tx_hash / bind_block_number。
  保留公开元数据 public_key / fingerprint / key_algorithm / software_version / vehicle_id。
  => **GAP-1 消除**（未认证调用者无法区分 binding/key 是否 ACTIVE）。
- PROBE 3（仅 X-Aegis-Gateway-Id 部分头）：HTTP 401（强制 GatewaySignature，fail-closed）。=> 认证框架不降级。
- 对照：baseline（修前旧代码）未认证响应确实返回 binding_status=ACTIVE / identity_status=ACTIVE /
  key_identity_status=ACTIVE（见 live-unauth-body-baseline-before-fix.json）——复现审计 GAP-1 属实。
- 认证路径完整回归：由源码守卫测试证明 if profileAuthorized 分支仍写入 5 个字段；SEC-01 signed 证据（FIX-V292-SEC-01、
  live-signed-body.json 显示 ACTIVE + OTA_INSTALL + DIGITAL_KEY）在 SEC-01 已验证，本卡不改认证路径逻辑。

## 5. 环境与数据说明
- 真机验证在共享生产栈（docker）执行；cloud-api 服务 rebuild+restart（QA 门禁）。未启停其它容器；未改 DB schema；
  未改迁移；未改协议契约/数据模型；未创建 hermes-verify-*。
- 使用 SEC01-GW1 登记测试网关（SEC-01 遗留，前缀 SEC01- 隔离）做 live probe；该测试数据可清理。
- HEAD 于本卡提交时 = b6ade6c（并发 FIX-V292-TOOLS-02 fix 提交，chain 范围）；与本次 allowed paths 无重叠，工作树对
  vehicle.go / fix_v292_sec02_gate_test.go 的 diff 相对 HEAD 干净。
- 工作树既有 G1 卫生积压（大量未提交，TASK-002）与本卡无关；本卡提交仅 add 自己的 3 个受控文件（vehicle.go、
  fix_v292_sec02_gate_test.go、evidence 本目）。

## 6. 遮蔽范围如实描述（final-report 承诺禁止过誉）
- 未认证 / 非本 gateway 调用者响应：**不含** binding_status / identity_status / key_identity_status /
  bind_tx_hash / bind_block_number。保留的公开元数据：gateway_id / vehicle_id / public_key /
  public_key_fingerprint / key_algorithm / software_version / profile_version / last_profile_sync_source /
  authorization_status=AUTH_REQUIRED / active_grants = []。
- 认证调用者（profileAuthorized=true）：完整 profile，含 5 个敏感字段 + 活动 grants（OTA_INSTALL + DIGITAL_KEY），
  语义与 SEC-01 一致。

## 7. ROLLBACK
git revert 本卡提交（仅 http handlers 受限文件 + evidence）；遮蔽逻辑可逆；无迁移。

## 8. 边界与遗留
- 未改动：packages/、contracts/、migrations/、tools/、docs/、DB schema、协议契约、数据模型。
- 遗留：SEC01-GW1 测试登记数据留于共享 DB（可手动清理）。
- 下游：audit 复验本卡（children t_b9fff926）。