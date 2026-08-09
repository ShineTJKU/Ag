# AegisDrive audit-FIX-V292-SEC-01 安全审计报告（NEW-GAP-D 复验）
> 日期：2026-08-09 | 看板卡：t_1feff114 | 角色：auditor（独立复验·只读）| 分支：main | HEAD：53474dc
> 模式：只读核对 + 正式测试重跑 + live probe 复现；禁止 git 写 / 禁改代码 / 禁启动容器

## 0. 核对起点声明
- 审计源：FIX-V292-SEC-01 final-report + 七件套（evidence/v29/v292-fix-sec-01/20260809-053521/）。
- 权威缺口定义：FINAL-V292-REAUDIT（evidence/v29/v292-reaudit/20260809-045416/audit-report.md §3.7 + §6 NEW-GAP-D）：
  「GET /gateways/{id}/profile JWT-free 未认证暴露活动数字钥匙授权（key_id/subject/scopes/vehicle）」= MAJOR(安全)，
  认证边界缺口（IDOR 式未认证枚举读授权面）。消除方式=对该读路由加 GatewaySignature/proof-of-possession
  或对未认证返回剥离授权。
- 授权状态：本卡为独立复验（只读），body 明示 TEST COMMANDS=curl/认证回归正式命令独立执行 + 代码读核 +
  checksums 重算。允许在 evidence/v29/v292-fix-sec-01-audit/<ts>/ 落盘证据。
- 边界遵守：未改任何源文件；未启停容器（cloud-api 为 FIX 卡遗留已在跑，仅探测）；未写 git（本目录证据为新增未提交文本，非 git 写操作）。

## 1. 分支/HEAD/提交链/工作区
- HEAD = 53474dc（FIX-V292-SEC-01 evidence commit），父 672717b（fix commit），父 8b87548（并发 TOOLS-01）。
- FIX 提交 672717b 仅含 5 个文件，全部在 apps/cloud-api-go/internal/http/**（允许路径内）：
  router.go、handlers/vehicle.go、middleware/optional_gateway_signature.go(new)、
  handlers/fix_v292_sec01_gate_test.go(new)、middleware/optional_gateway_signature_test.go(new)。
- 工作树对 672717b 的 5 文件 diff = 空（无提交后漂移）。environment.json 记录 head_at_commit_time=8b87548 与
  提交链一致（fix 提交父 = 8b87548，并发链记录诚实）。

## 2. 证据文档清单（角色 + 置信度）
| 文档 | 角色 | 置信度 |
|---|---|---|
| v292-fix-sec-01/20260809-053521/final-report.md | FIX 实现卡结论 | 已读，与代码基本一致，但 §2 有过誉（见 GAP-1） |
| 同批次 checksums.sha256 | 证据完整性 | 独立重算 25/25 PASS |
| 同批次 live-unauth-body.json / live-unauth-http.txt | 未认证 probe 证据 | 与我独立复现一致 |
| 同批次 live-signed-body.json / live-signed-http.txt | 认证路径证据 | checksum 通过；我无 SEC01-GW1 私钥未独立复现签名 probe（工具限制非缺陷） |
| 同批次 stdout/*（build/test/live） | 实现时测试输出 | 与我的独立重跑一致 |
| v292-reaudit/…/audit-report.md §3.7/§6 | NEW-GAP-D 权威定义 | 范围权威 |

## 3. 逐项核对（每条附文件:行号 / 命令输出）
### 3.1 代码真实性（服务端强制，非前端隐藏）——通过
- router.go（672717b）把 profile 路由包进 OptionalGatewaySignature（见 git show 672717b -- router.go）。
- middleware/optional_gateway_signature.go：无签名头→放行未认证；任一 X-Aegis-* 头→强制完整 GatewaySignature
  校验（缺失/无效→401 fail-closed）。判定逻辑 hasAnySignatureHeader 覆盖 7 个请求签名头。
- handlers/vehicle.go GetGatewayProfile：
  - line~746 VerifiedGatewayFromContext + profileAuthorized := verified.GatewayID != "" && verified.GatewayID == gatewayID。
  - OTA grant 查询 gated on `if profileAuthorized && vehicleID != ""`；DIGITAL_KEY 授权查询同样 gated（2 处）。
  - !profileAuthorized → authStatus="AUTH_REQUIRED"；active_grants 初始化为非 nil 空切片。
- VerifiedGatewayFromContext 复用冻结 GatewaySignature 中的既有实现（gateway_signature.go:244），非重复造轮子。
=> 服务端强制确认。认证路径（RIG-GATEWAY-SIG / 生产 C++ gateway 走签名通道）语义不回退。

### 3.2 独立重跑正式测试——全部 PASS
- go build ./...（go1.24.13）：exit 0。
- go test ./internal/http/... -count=1：exit 0（handlers/middleware/response ok）。
- handlers TestFIXV292SEC01 -v：3/3 PASS（RequiresProofOfPossession / UnauthorizedStripsGrants /
  ActiveGrantsSerializedFromSlice）。
- middleware TestFIXV292SEC01 -v：PASS（hasAnySignatureHeader 5 子例 + NoHeadersPassesThrough +
  PartialHeaderEnforcesMandatory→401 fail-closed）。审计日志 WARN(dial 127.0.0.1:1) 为密闭测试死端口写日志预期行为，非失败。

### 3.3 独立 live probe 复现（cloud-api 已在跑，未启动容器）
- PROBE 1（unauth GET /api/v1/gateways/SEC01-GW1/profile）：HTTP 200，active_grants=[ ]，
  authorization_status=AUTH_REQUIRED，无 key_id/release_id/subject_id/scope/valid_until/chain_confirmed。
  => NEW-GAP-D **核心授权面已剥离，闭合**。
- PROBE 3（仅 X-Aegis-Gateway-Id 部分头）：HTTP 401（强制 GatewaySignature，fail-closed）。=> 不降级。
- PROBE 2（合法签名）：无 SEC01-GW1 私钥未独立复现；以 FIX 卡 live-signed-body.json（checksum 通过，
  显示 ACTIVE+OTA_INSTALL+DIGITAL_KEY 含 key_id/scopes/chain_confirmed）为证据，且认证路径由冻结 GatewaySignature
  + 上述 middleware 测试覆盖。标记「未独立复现」为工具限制，非缺陷。

### 3.4 NEW-GAP-D 闭合判定（对照权威定义）
NEW-GAP-D 缺口=「未认证暴露活动数字钥匙授权（key_id/subject/scopes/vehicle）」。
当前：未认证响应不再含任何授权材料（active_grants 空 + AUTH_REQUIRED），proof-of-possession 绑定 gateway。
=> **NEW-GAP-D 实质闭合**（授权面枚举关闭）。

## 4. 迁移链记录完整性
- 本卡 PUBLIC CONTRACT CHANGE=是（A8 治理批准），DATABASE MIGRATION=无（无 schema 变更）。
- 未触碰迁移链（1..59∪63..67），无 up60-62 占用。完整。

## 5. 缺口列表
### GAP-1（MAJOR·证据/安全边界准确性）final-report §2 过誉，与其自身证据矛盾
- 现象：final-report §2 声称未认证响应「不暴露 binding/keys 是否 ACTIVE」。但代码（vehicle.go response.Success
  无条件序列化 binding_status/identity_status/key_identity_status/bind_tx_hash/bind_block_number/public_key/
  public_key_fingerprint）与 FIX 卡自捕获 live-unauth-body.json，以及我独立 live probe 均显示未认证响应
  **确实返回** binding_status=ACTIVE、identity_status=ACTIVE、key_identity_status=ACTIVE、vehicle_id=SEC01-V1，
  以及 public_key/public_key_fingerprint/key_algorithm。
- 影响：报告对下游 REAUDIT/FINAL-V292 构成误导——读者会相信未认证调用者看不到 binding/key ACTIVE 状态，
  事实相反。致 clean PASS 的解锁依据不足。
- 消除方式（任选）：
  (a) 修报告将其改为与实现一致（未认证仅返回非敏感元数据，本实现已剥离 active_grants；binding/key 生命周期
      状态仍返回，属于超出 NEW-GAP-D 范围的非授权材料元数据，需记录为已接受/外范围）；或
  (b) 在 GetGatewayProfile 对 !profileAuthorized 亦遮蔽 binding_status/identity_status/key_identity_status/
      bind_tx_hash/bind_block_number（彻底对齐“不暴露”声明）；或
  (c) 正式风险接受：binding/key 状态 + 本就公开的 EC 公钥/fingerprint + vehicle_id 判定为非敏感元数据、明确落档。

### GAP-2（MINOR）documentation 完整性
- final-report §5 称「认证路径真机回归使用登记测试网关（生产无已登记 ACTIVE/VERIFIED gateway）」。属实但应
  明确 SEC01-GW1 登记数据仍留共享 DB 待清理；报告已提及，非阻断。INFO 档。

### 无 BLOCKER。NEW-GAP-D 核心授权面闭合已独立实证；唯一阻断 clean PASS 者为 GAP-1 过誉（MAJOR）。

## 6. 结论（二元）
**需人工复核（NOT clean PASS）**
- 判定依据（fail-closed，不注水）：
  1. NEW-GAP-D **核心授权面闭合已独立实证**：未认证响应剥离全部 active_grants（OTA+DIGITAL_KEY 授权材料）、
     AUTH_REQUIRED、proof-of-possession 绑定 gateway、部分头强制 401。测试重跑全绿（build exit 0、
     http 套件 exit 0、handlers 3/3、middleware PASS）。代码服务端强制属实。
  2. 但 final-report §2「不暴露 binding/keys 是否 ACTIVE」与实现/自证证据/我的独立复现**直接矛盾**（MAJOR）。
     报告作为下游 REAUDIT/FINAL-V292 的解锁依据，其安全边界声明失真，无法判 clean PASS。
- 排除项：GAP-1 不重开 NEW-GAP-D 本身（该缺口定义=授权材料枚举，已闭合；残余为生命周期状态+公开公钥+
  vehicle_id 元数据，非授权材料）。阻断点为「证据准确性/边界声明失真」，非「核心漏洞未修」。

## 7. 审计不变性声明
- 本审计只读：未修改任何源文件；未执行 git 写操作（仅 git rev-parse/log/show 只读）；未启动/停止容器
  （cloud-api= FIX 卡遗留已在跑，仅对其发起 http GET）；未创建 hermes-verify-*。
- 新增证据仅写入证据路径 evidence/v29/v292-fix-sec-01-audit/20260809-0545-054118/。
- 复验结论：NEW-GAP-D 核心闭合【实证 PASS】；clean 解锁【被 GAP-1 阻断】→ 需人工复核。

## 下游解锁说明
- 复验 PASS（核心）成立，但 clean 解锁因 GAP-1（MAJOR 报告过誉）**未满足**。建议 supervisor 依 GAP-1
  消除方式 (a)/(b)/(c) 之一处理后，再对 REAUDIT/FINAL-V292 做 clean 放行；期间禁止以本报告作为
  「未认证不暴露 binding/key ACTIVE」的背书。
