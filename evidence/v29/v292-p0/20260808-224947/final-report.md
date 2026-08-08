# P0-6 low-S 修复 — evidence final-report (AegisTrust V2.9.2)

- 任务: AegisTrust V2.9.2 P0-6 (kanban t_19fe16868073c, assignee backend-dev)
- 角色: backend-dev (云端后端开发工程师)
- commit: c1282c4 feat(cloud-api): P0-6 ... (t_19fe16868073c)
- base_commit(HEAD at commit): 9fc30bf (会话中并发 P0-1 HTTP wiring 提交 9fc30bf 落在 0bfea60 之上，本卡堆叠于 9fc30bf)
- timestamp: 2026-08-08 22:49 (+08:00)
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-6;
        docs/project-history/2026-08-08_v292_p0_implementation.md P0-6(D5/D8);
        任务卡 t_19fe16868073c body (开发授权).
- 审计缺陷: "high-S 被当前验签接受" — 云侧 VerifyGatewaySignature 用
  ecdsa.VerifyASN1，接受可被伪造的 high-S 孪生签名 (r, n-s)。

## 修复内容

1. `cloud-api-go/internal/infrastructure/crypto/gateway_signature.go`:
   `VerifyGatewaySignature` 由 `ecdsa.VerifyASN1` 改为 显式
   **ASN.1 DER 严格解析 + r/s 范围 (0<r<n, 0<s<n) + low-S 强制 (s<=n/2) 否则拒绝**,
   再以 `ecdsa.Verify(R,S)` 做底层曲线校验；trailing data / 缺 r,s / 空签一律拒绝。
   `SignGatewaySignature`(test/CLI helper) 改为签名后 low-S 归一化(与验证端一致)。
   新增包级 p256N / p256NOver2 常量。
2. `cloud-workers-go/internal/protocol/verify.go`(untracked 但被 committed
   `evidence/raw.go` 依赖的生产路径) 施加同一低-S 修复，证据事件签名验证同样强制 low-S。
3. 9 项测试全覆盖（见下 验收 ①）。

硬边界遵守: 无 hermes-verify-* 脚本；脚本=目标验收规格即是本报告 + 正式命令输出。

## 验收 ① 9 项测试 (P0-6 closure plan)

| # | 场景 | 结果 | 证据 |
|---|------|------|------|
| 1 | VALID_LOW_S -> ALLOW | PASS | TestP06Verify_LowSAllowed (crypto) |
| 2 | VALID_HIGH_S -> DENY | PASS | TestP06Verify_HighSDenied (构造 (r,n-s) 孪生) |
| 3 | MALFORMED_DER -> DENY | PASS | TestP06Verify_MalformedDERDenied (5 case) |
| 4 | R_ZERO -> DENY | PASS | TestP06Verify_RZeroDenied |
| 5 | S_ZERO -> DENY | PASS | TestP06Verify_SZeroDenied |
| 6 | WRONG_KEY -> DENY | PASS | TestP06Verify_WrongKeyDenied |
| 7 | BODY_MUTATED -> DENY | PASS | TestP06Verify_BodyMutatedDenied + 集成 BodyTamper_Rejected |
| 8 | NONCE_REPLAY -> DENY | PASS | 集成 NonceReplay_Rejected (real-DB) |
| 9 | EXPIRED_TIMESTAMP -> DENY | PASS | 集成 StaleTimestamp_Rejected (real-DB) |

cloud-workers-go 证据路径同一低-S 契约: TestP06Protocol_VerifyGatewaySignature_{LowSAllowed,HighSDenied,ZeroAndMalformed} 全 PASS。

## 验收 ② 生产验签路径 low-S 强制

- cloud-api-go HTTP gateway 签名: `middleware/gateway_signature.go:224 -> crypto.VerifyGatewaySignature`
  经 low-S 强制(本卡修复)。集成 NormalPath_Accepted 验证真实低-S 请求被接受。
- cloud-workers-go 证据路径: `evidence/raw.go:332 -> protocol.VerifyGatewaySignature` 经 low-S 强制(本卡修复)。
- Envelope 签名路径: `packages/canonical/signed_operation.go VerifyAuthenticated` 在 P0-1 已 low-S 强制（复查无回归）。

## 验收 ③ e2e 回归 + 模块全绿

| 项 | 结果 | stdout |
|---|---|---|
| cloud-api-go go build ./... | PASS exit 0 | stdout/build.txt |
| cloud-api-go go vet ./... | PASS exit 0 | stdout/vet.txt |
| cloud-api-go crypto 单测(含 P0-6 7项) | 30/30 PASS | stdout/test-crypto-lows.txt |
| cloud-api-go 全模块 unit sweep | PASS | stdout/test-module-unit.txt |
| middleware 集成(real-DB, 7 scenario) | 7/7 PASS | stdout/test-mw-integration.txt |
| cloud-workers-go protocol+evidence 单测 | PASS | stdout/test-workers-lows.txt |
| e2e_no_vehicle_test.py 回归 (docker 全栈) | PASS=19 FAIL=0 | stdout/e2e-regression.txt |

## D5 诚实边界 (fail-closed)

- 发送端 low-S 归一化: 已在 Go `SignGatewaySignature`(cloud-api-go + cloud-workers-go) 完成，
  Go 端签名恒低-S，与验证端一致。
- **gateway-cpp 生产 signer(BCrypt/OpenSSL 路径)未在本卡改**: 该 C++ signer 现产 high-S ~50%
  (无 low-S 归一化)。D5 要求"若 gateway-cpp 现产 high-S 先修 signer 再开严格 verifier"。
  但 `cockpit-runtime/gateway-cpp/` 整目录在 git 中为 **untracked**(尚未纳入提交链)，
  直接改动/提交会卷入巨大未提交工作树("不要提交大杂烩")，故本卡不改 gateway-cpp。
  已定位精确改动点(见 final-report of implementation artifact)，作为 REQUIRED 后续项：
  - Windows `gateway_signing.cpp`: BCryptSignHash 得 raw(r||s) 后，若 s>n/2 则 s=n-s 再 DER 编码。
  - Linux `linux_crypto.cpp sign_ecdsa_p256_sha256`: ECDSA_do_sign 后 ECDSA_SIG_get0 得 r,s，
    若 s>n/2 归一化再 i2d_ECDSA_SIG。
  风险说明: 当前运行中 cloud-api 容器仍是旧(非严格)verifier，故 C++ gateway 的 high-S 签名不会
  立即被拒；但若后续部署本卡严格 verifier 而 C++ signer 未归一化，真实 gateway 请求会间歇性失败。
  该 signer 归一化必须在严格 verifier 上线前完成 —— 是 P0-7(或配套修复) 的硬前置。

## D8 CLOSED 判据 12 条 (诚实，本卡只覆盖验签完整性子集)

- ① 正式 HTTP ingress (gateway 签名 middleware) — YES(被本卡修复的路径)
- ② 非 test code 生产调用链 (middleware/vehicle.go/evidence raw.go -> VerifyGatewaySignature) — YES
- ③-⑫: 分属 P0-1..P0-11/FINAL(operation_id 贯穿 / 4-validator Besu / Settlement / Transition /
  authoritative state / AuditBundle 等)。本卡只交付"签名认证完整性 MAJOR"修复，不覆盖闭环其它判据。
- **结论状态: IMPLEMENTED + LOW_S_ENFORCED (生产网关签名验签 high-S 拒绝实证 + 9 项测试全 PASS);
  不写 CLOSED**（全链 CLOSED 待 P0-7/8/9/10/11 + FINAL）。

## 变更说明 (交付模板)

- 改了什么 (文件级):
  - M apps/cloud-api-go/internal/infrastructure/crypto/gateway_signature.go (VerifyGatewaySignature
    low-S/DER/range 强制 + SignGatewaySignature 归一化 + p256N/p256NOver2)
  - A apps/cloud-api-go/internal/infrastructure/crypto/gateway_signature_lows_test.go (7 项 crypto 低-S 测试)
  - A apps/cloud-workers-go/internal/protocol/verify.go (untracked 镜像，低-S 修复，被 committed raw.go 依赖)
  - A apps/cloud-workers-go/internal/protocol/verify_lows_test.go (证据路径低-S 测试)
- 为什么: P0-6 closure_plan/P0 实现文档; 审计 MAJOR "high-S 被当前验签接受"；D5 发送端+验证端同改。
- 怎么验证: 正式命令 + real-DB 集成 + docker 全栈 e2e 回归全部落盘到
  evidence/v29/v292-p0/20260808-224947/。9 项测试全 PASS, e2e PASS=19 FAIL=0。