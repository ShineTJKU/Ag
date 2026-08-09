# AegisDrive audit-FIX-V292-SEC-02 安全审计报告（GAP-1 遮蔽复验）
> 日期：2026-08-09 | 看板卡：t_b9fff926 | 角色：auditor（独立复验·只读）| 分支：main | HEAD=a53775d（证据），审计读核代码于 96404c5
> 模式：只读核对 + 正式测试独立重跑 + live probe 独立复现；禁止 git 写 / 禁改代码 / 禁启动容器

## 0. 核对起点声明
- 审计源：FIX-V292-SEC-02 final-report + 七件套（evidence/v29/v292-fix-sec-02/20260809-060349/）。
- GAP-1 权威来源：audit-FIX-V292-SEC-01（t_1feff114）audit-report.md（evidence/v29/v292-fix-sec-01-audit/
  20260809-0545-054118）GAP-1（MAJOR·证据/安全边界准确性）：未认证响应仍返回 binding_status/identity_status/
  key_identity_status=ACTIVE + bind_tx_hash/bind_block_number，与 final-report §2「不暴露 binding/keys 是否 ACTIVE」矛盾。
  supervisor 安全架构裁决采用消除方式 (b)：GetGatewayProfile 对 !profileAuthorized 遮蔽这 5 个敏感字段。
- 授权状态：本卡为独立复验（auditor·只读），body 明示禁改代码/禁 git 写/禁启停容器/禁 hermes-verify-*；
  允许仅在 evidence/v29/v292-fix-sec-02-audit/<ts>/ 落盘。
- 端口注：cloud-api 容器实际宿主映射为 127.0.0.1:8000（docker port 显示 8000/tcp->0.0.0.0:8000），
  非 body 所写 8001。以真实端口 8000 探测成功，差异已如实记录（body 路径/端口误差不改审计结论）。

## 1. 分支/HEAD/提交链/工作区
- 分支：main（dir workspace C:\Users\29170\Desktop\AegisDrive）。
- HEAD = a53775d（FIX-V292-SEC-02 证据提交），父 96404c5（FIX-V292-SEC-02 fix），父 b6ade6c（并发 FIX-V292-TOOLS-02）。
  提交链线性干净，父子关系连续：b6ade6c → 96404c5 → a53775d。
- fix 提交 96404c5 仅含 2 文件（ALLOWED PATHS 内）：vehicle.go（遮蔽逻辑）+ fix_v292_sec02_gate_test.go（新守卫测试）。
- 证据提交 a53775d 仅含 27 文件，全部在 evidence/v29/v292-fix-sec-02/20260809-060349/ 下。
- 两提交无越界（无 migrations/contracts/protocol/frontend/DB schema 改动）。git log 96404c5..HEAD 无额外提交（proof 无隐藏提交）。
- 工作树对 2 个 FIX 文件 vs HEAD 无 drift（git status --porcelain 空）→ 无提交后漂移/篡改。

## 2. 证据文档清单（角色 + 置信度）
| 文档 | 角色 | 置信度 |
|---|---|---|
| v292-fix-sec-02/20260809-060349/final-report.md | FIX 卡结论 | 已读；§6 遮蔽范围与本审计独立验证一致，无过誉 |
| 同批次 checksums.sha256 | 证据完整性 | 独立重算 26/26 MATCH（0 mismatch / 0 missing / 0 extra） |
| 同批次 artifacts/live-unauth-body-fixed.json | 修复后未认证 probe | 与我独立 probe 逐字段一致（仅 request_id/timestamp 按请求变化） |
| 同批次 artifacts/live-unauth-body-baseline-before-fix.json | 修前泄漏复现 | 显示 ACTIVE×3 + bind hash/block，复现 GAP-1 属实 |
| 同批次 stdout/*（build/test/live）| 实现时测试输出 | 与我的独立重跑一致 |
| audit-FIX-V292-SEC-01 audit-report.md | GAP-1 权威定义 | 范围权威 |
| 代码 vehicle.go（96404c5）| 遮蔽实现 | 行号级读核通过 |

## 3. 逐项核对
### 3.1 代码读核——通过
- vehicle.go:744 `profileAuthorized := verified.GatewayID != "" && verified.GatewayID == gatewayID`
  → 未认证（verified.GatewayID==""）或跨 gateway 均 false。
- vehicle.go:938-949 resp map 无条件仅含公开元数据；vehicle.go:958-964 `if profileAuthorized {` 内才写入
  binding_status/identity_status/key_identity_status/bind_tx_hash/bind_block_number（服务端强制遮蔽，非前端隐藏）。
- vehicle.go:850-854 `if !profileAuthorized { authStatus="AUTH_REQUIRED" }`（NEW-GAP-D 保留）。
- => 遮蔽为服务端强制，位置在响应序列化前（response.Success(w,r,resp) 之前），不可被前端绕过。

### 3.2 独立重跑正式测试——全部 PASS
- go build ./...：exit 0（go1.24.13 windows/amd64）。
- go test ./internal/http/... -count=1：exit 0（handlers/middleware/response ok）。
- handlers TestFIXV292SEC02 -v：3/3 PASS（CommonMetadataEmittedUnconditionally /
  SensitiveLifecycleFieldsGatedOnProofOfPossession / ActiveGrantsStrippingPreserved）。
- handlers TestFIXV292SEC01 -v：3/3 PASS（SEC-01 守卫回归不破）。
- middleware TestFIXV292SEC01 -v：PASS（5 子例 + NoHeadersPassesThrough + PartialHeaderEnforcesMandatory→401 fail-closed；
  WARN 为密闭测试死端口写审计日志预期行为，非失败）。

### 3.3 独立 live probe（cloud-api 在跑：aegisdrive-cloud-api Up(healthy)，未启动容器）
- PROBE 1（unauth GET /api/v1/gateways/SEC01-GW1/profile，无签名头）：HTTP 200；
  active_grants=[]；authorization_status=AUTH_REQUIRED；响应中【不存在】binding_status/identity_status/
  key_identity_status/bind_tx_hash/bind_block_number；保留 public_key/public_key_fingerprint/key_algorithm/
  software_version/vehicle_id → GAP-1 遮蔽生效。
- PROBE 3（仅 X-Aegis-Gateway-Id 部分签名头）：HTTP 401（强制完整 GatewaySignature，fail-closed）。=> 认证框架不降级。
- 对照 baseline-before-fix.json 显示修前确返回 ACTIVE×3 + bind 元数据（复现 GAP-1 属实），修复后消失。

### 3.4 NEW-GAP-D 不回退——通过
active_grants 仍为非 nil 空切片 + AUTH_REQUIRED（vehicle.go:947 + 850-854；SEC-01 UnauthorizedStripsGrants 3/3 PASS；
SEC-02 ActiveGrantsStrippingPreserved 显式断言）。授权面枚举不回退。

### 3.5 final-report 遮蔽范围声明与代码/证据一致——通过（无过誉）
final-report §6 声明 unauthenticated 仅含 gateway_id/vehicle_id/public_key/public_key_fingerprint/key_algorithm/
software_version/profile_version/last_profile_sync_source/authorization_status=AUTH_REQUIRED/active_grants=[]，
且认证调用者含 5 敏感字段 + 活动 grants。与我独立 probe 返回逐字段一致，代码 958-964 亦如此。声明如实，未过誉。

### 3.6 checksums 独立重算——MATCH（26/26）
对 26 个内容文件（不含 checksums.sha256 自身）逐字节 SHA-256 重算，与 manifest 全匹配；无 mismatch/missing/extra。
七件套齐全（final-report/checksums/commands/environment/go-version/manifest/source/timestamp + artifacts + stdout）。

### 3.7 提交边界——通过
96404c5 仅 vehicle.go + fix_v292_sec02_gate_test.go（均属 apps/cloud-api-go/internal/http/handlers/，ALLOWED）；
a53775d 仅 evidence 27 文件。无越界。工作树 2 文件 vs HEAD 无 drift。

## 4. 迁移链记录完整性
- 本卡 PUBLIC CONTRACT CHANGE=是（治理 A10 预批准），DATABASE MIGRATION=无（无 schema/迁移改动）。
- commit 边界核对：两提交无 migrations/ 下任何变更；未触碰迁移链（1..59∪63..67），无 up60-62 占用。完整。

## 5. GAP 列表
- GAP-1（MAJOR）【已消除·实证关闭】：未认证响应不再返回 binding_status/identity_status/key_identity_status/
  bind_tx_hash/bind_block_number。独立 code 读核 + 3 组正式测试 + 独立 live probe（200 无敏感字段）+ checksum 26/26
  + 提交边界，五方交叉实证。final-report §6 声明与实现/证据一致，无过誉。
- GAP-2（MINOR·遗留 INFO）：SEC01-GW1 测试登记数据仍留共享 DB（final-report §8 已声明），非阻断。
- 无 BLOCKER。无 NEW 缺口。

## 6. 结论（二元）
**PASS（clean，GAP-1 消除实证）**
- 判定依据（全部独立验证，非 FIX 卡自报）：
  1. 代码读核 vehicle.go:958-964：5 敏感字段仅在 if profileAuthorized 内写入，服务端强制，序列化前，不可绕过。
  2. go build exit 0；go test ./internal/http/... exit 0；SEC-02 3/3、SEC-01 handlers 3/3、SEC-01 middleware PASS。
  3. 独立 live probe：未认证 200 且 5 字段【不存在】（与 public_key 等公开元数据并存）；部分头 401 fail-closed。
  4. NEW-GAP-D 不回退（active_grants=[] + AUTH_REQUIRED 独立实证）。
  5. final-report §6 遮蔽范围与代码/独立 probe 逐字段一致，无过誉。
  6. checksums.sha256 独立重算 26/26 MATCH；七件套齐。
  7. 提交仅含 ALLOWED PATHS（vehicle.go + 测试 + evidence 27 文件），无越界，工作树无 drift。

## 7. 审计不变性声明
- 本审计只读：未修改任何源文件；未执行 git 写操作（仅 rev-parse/log/show，均为只读）；未启动/停止任何容器
  （cloud-api 为 FIX 卡遗留已在跑，仅对其发起 http GET/POST 探测）；未创建 hermes-verify-*。
- 新增证据仅写入 evidence/v29/v292-fix-sec-02-audit/20260809-060906/（audit-report.md + stdout 探针留档），
  符合 Gate/审计单文件约定。
- 复验结论：GAP-1（MAJOR）消除【实证 PASS】；下游 REAUDIT2-V292（t_7c3a3484）可解锁。

## 下游解锁说明
本卡 done PASS → 为 REAUDIT2-V292（t_7c3a3484）双亲之一（另一亲 = audit-FIX-V292-TOOLS-01）贡献达标，
dispatcher 可自动 promote 收官复验。
