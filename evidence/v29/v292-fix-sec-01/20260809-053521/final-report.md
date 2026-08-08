# FIX-V292-SEC-01 final report — profile 读路由认证边界修复 (NEW-GAP-D 消除)

- 角色：backend-dev（实现 · 安全整改卡）
- 看板卡：t_7b92dd95
- 治理批准：evidence/v29/governance-preapprovals.md A8（supervisor 2026-08-09 登记，PUBLIC CONTRACT CHANGE=是）
- 审计来源：FINAL-V292-REAUDIT（evidence/v29/v292-reaudit/20260809-045416/audit-report.md §3.7 / §6 NEW-GAP-D，MAJOR 安全）
- BASE COMMIT：f006b1a；HEAD 于提交时 = 8b87548（并发 chain-dev FIX-V292-TOOLS-01 commit，与本次路径无重叠）
- 结论：**FINAL STATUS = PASS**

## 0. 核对起点声明
- 开工先读：FINAL-V292-REAUDIT audit-report.md（NEW-GAP-D 整改结论）、governance-preapprovals.md A8、kanban 卡 body。
- docs/project-history/implementation/ 目录不存在（整改链以 evidence/v29/ FIX 系列为权威），与父卡判定一致。
- 授权状态：本卡 body 明示含开发授权字样（消除 NEW-GAP-D 的安全整改），已获 A8 治理批准，允许编码。
- 本次改动全部落在卡内 ALLOWED PATHS（apps/cloud-api-go/internal/http/**）：router.go、handlers/vehicle.go、新增 middleware + 2 测试文件。

## 1. 漏洞（复现，整改前）
运行中旧代码（未改前 cloud-api）unauth GET /api/v1/gateways/P08-GW1/profile 返回 HTTP 200 + 完整授权面：
- active_grants 含大量活动 OTA_INSTALL grants（release_id/scope_value/campaign_id/expires_at）
- 含活动 DIGITAL_KEY authorizations（KEY-P09DK-*：key_id/subject_id/scopes[unlock,start]/valid_until_epoch/chain_confirmed）
- authorization_status=ACTIVE
=> 认证边界缺口（IDOR 式未认证枚举读授权面），与审计判定完全一致。

## 2. 整改实现（服务端强制，非前端隐藏）
（a）读路由绑定 proof-of-possession：新增 middleware.OptionalGatewaySignature（复用已冻结测试的 GatewaySignature 校验核心）。无任何签名头 → 放行到处理器（未认证）；出现任一签名头 → 强制完整 GatewaySignature 校验（不完整/无效 → HTTP 401，fail-closed，绝不降级为部分读取）。
（b）处理器 GetGatewayProfile 根据 proof-of-possession 决定披露面：
  - 未认证，或已验证 gateway 与请求 gateway 不一致 → 返回最小非敏感元数据，active_grants 剥离为空数组，authorization_status=AUTH_REQUIRED（不暴露 key_id/subject/release/scope/valid_until/chain_confirmed，不暴露 binding/keys 是否 ACTIVE）。
  - 合法已认证（Valid X-Aegis-* 签名且绑定 gateway == 请求 gateway）→ 返回完整 profile（含活动 OTA/DK grants）语义不回退。
- 该路由的 OTA 与 DIGITAL_KEY 两处 grant 查询均以 profileAuthorized 门禁；authenticated 合法调用（如 RIG-GATEWAY-SIG / 生产 C++ gateway 走签名通道）不受影响。
- 生产路由（OTA/DK/V2X 既有入口、GatewaySignature 保护组、JWT 组）均未改动。

## 3. 正式测试命令（可重跑，输出留档）
| 命令 | 结果 |
|---|---|
| go build ./... | exit 0 |
| go test ./internal/http/... -count=1 | exit 0（handlers ok, middleware ok, response ok）|
| go test ./internal/http/handlers/ -run TestFIXV292SEC01 -v | 3/3 PASS |
| go test ./internal/http/middleware/ -run TestFIXV292SEC01 -v | 3/3 PASS（含 fail-closed 401）|

新增测试：
- handlers/fix_v292_sec01_gate_test.go：源码守卫测试（无需 DB）证明 GetGatewayProfile 强制 proof-of-possession、两条 grant 查询均门禁、未认证设 AUTH_REQUIRED、active_grants 为空切片。
- middleware/optional_gateway_signature_test.go：无头放行 / 任一头出现即强制 401（fail-closed）。

## 4. 真机验证（重建并重启 cloud-api 运行修复后代码；任务 QA 门禁要求）
- PROBE 1（未认证，无签名头）：HTTP 200，authorization_status=AUTH_REQUIRED，active_grants=[ ]，无 key_id/release_id/subject_id/valid_until_epoch/scopes。=> **漏洞闭合**
- PROBE 2（合法签名 proof-of-possession）：HTTP 200，authorization_status=ACTIVE，active_grants=[OTA_INSTALL, DIGITAL_KEY]（含 key_id/scopes/unlock/valid_until_epoch/chain_confirmed）。=> **认证路径回归绿，合法调用语义不回退**
- PROBE 3（部分签名头，仅 X-Aegis-Gateway-Id）：HTTP 401（强制 GatewaySignature，fail-closed）。=> **不降级**
- 无签名/无效签名 → 绝不返回完整授权面；已认证跨 gateway 读取 → profileAuthorized=false → 不泄露。

## 5. 环境与数据说明
- 真机验证在共享生产栈（docker，project=docker）执行；cloud-api 服务 rebuild+restart（QA 门禁：更新相关 composition/配置→启动验证栈→真实验证）。未启停其它容器；未改 DB schema；未改迁移；未改协议契约/数据模型；未创建 hermes-verify-*。
- 为证明“认证路径仍返回完整 profile”，按 canonical e2e 既有语义向共享栈登记专用测试网关 SEC01-GW1（固定 P-256 key + 活动 OTA grant + 活动 DIGITAL_KEY authorization，前缀 SEC01- 隔离）。该测试数据不进生产业务流，可清理。
- 工作树既有 G1 卫生积压（约 9471 行未提交，TASK-002）与本卡无关；本卡提交仅含 5 个 http 受限文件。

## 6. ROLLBACK
git revert 本卡 fe* 提交（仅含 5 个内部 http 文件）；配置/代码改动可逆；未生成迁移。

## 7. 边界与遗留
- 未改动：packages/、contracts/、migrations/、tools/、docs/、DB schema、协议契约、数据模型。
- 遗留：SEC01-GW1 测试登记数据留于共享 DB（可手动清理）；认证路径真机回归使用登记测试网关（生产无已登记 ACTIVE/VERIFIED gateway，无法用真实网关做签名回归，属环境事实，非缺失）。
- 下游：audit-FIX-V292-SEC-01（t_1feff114）独立复验。
