# RIG-GATEWAY-SIG — 车端 Gateway 签名测试 rig — final-report

**任务卡**: `t_19fe20dcb164b` (assignee=backend-dev, workspace=dir@AegisDrive)
**状态 (本卡范围)**: **DONE / IMPLEMENTED_VERIFIED** —— 7-item test green + e2e regression not degraded
**依据**: `docs/project-history/2026-08-08_v292_p0_implementation.md` D5 + P0-6；卡 `t_19fe20dcb164b`（P0-8 授权动作②，team-lead 署名）
**交付证据目录**: `evidence/v29/v292-p0/20260809-004234/`（七件套）

---

## 1. 范围声明（只做本卡范围）

本卡要求构建**模拟车端网关签名的 Go 测试 rig**，供 P0-9/10 E2E 与 cross-language low-S 向量（D5）使用：
1. canonical payload 签名（SignedOperationEnvelope 格式）+ **low-S normalization**；
2. 与 Cloud API verifier **互通验证**（直接调生产 `VerifyGatewaySignature`）；
3. 输出 **golden 向量供 C++ 对照**（RFC 6979 确定性，跨语言可复现）。

**边界（未做，也未改动生产行为）**：
- 未修改生产 signer/verifier（`internal/infrastructure/crypto/gateway_signature.go` 保持 P0-6 原样）。
- 未新增数据库迁移（本卡无 DB 变更；不需要 up-NN）。
- 仅新增 3 个文件（rig 包 + 测试 + CLI），不影响任何现有生产路径。

## 2. 实现内容（新增文件，全部只在 `apps/cloud-api-go` 内）

| 文件 | 职责 |
|---|---|
| `apps/cloud-api-go/internal/gatewaysigrig/rig.go` | 签名本体：`SignedOperationEnvelope`（canonical 结构）、stochastic low-S 签名（`SignLowS`/`SignEnvelopeLowS`，与生产 `SignGatewaySignature` 同格式）、RFC 6979 确定性签名器（golden vectors）、`NormalizeLowS`/`IsLowS`/`DEREncode` |
| `apps/cloud-api-go/internal/gatewaysigrig/rig_test.go` | 5 个测试：interop + high-S twin denied + golden determinism + golden interop + nine-item regression |
| `apps/cloud-api-go/cmd/gateway-sign-rig/main.go` | CLI：`golden`（3 域 golden vectors JSON）与 `sign`（随机 low-S + 生产 verifier 自校验） |

**签名格式**（与生产完全一致）：
- signing base = `protocol.RequestSigningBase(method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce)`（AEGIS-SIGN-V1）；
- 算法 = ECDSA-P256-SHA256，sig = lowercase-hex ASN.1 DER (r,s)；
- **low-S 强制**：`0 < s <= n/2`，high-S twin 一律拒绝（与 P0-6 硬化 verifier 相同规则）。

**RFC 6979 用法**：仅用于 golden vectors（`RFC6979_USAGE = TEST_VECTOR_ONLY`），生产签名走 stdlib 随机 k（`SignLowS`）。这是冻结约束，已在包注释固化。

## 3. 验证证据（正式命令实跑 + stdout 落盘）

| 命令 | 结果 | stdout 文件 |
|---|---|---|
| `go build ./...` (cloud-api-go) | exit=0 | `stdout/build.txt` |
| `go vet ./...` | exit=0 | `stdout/vet.txt` |
| `gofmt -l ./internal/gatewaysigrig ./cmd/gateway-sign-rig` | 空（全格式化） | `stdout/gofmt-l.txt` |
| `go test -count=1 -v ./internal/gatewaysigrig/` | 5/5 PASS | `stdout/rig-test-verbose.txt` |
| `go run ./cmd/gateway-sign-rig golden` | exit=0（3 域 golden vectors） | `stdout/golden-command.txt` + `artifacts/rig_golden_vectors.json` |
| `go run ./cmd/gateway-sign-rig golden`（第 2 次） | 与 run1 **byte-identical** | `artifacts/rig_golden_vectors_run2.json` |
| `go run ./cmd/gateway-sign-rig sign` | exit=0（生产 verifier 自校验通过） | `stdout/sign-command.txt` |
| `python tools/e2e_no_vehicle_test.py`（回归） | **PASS=19 FAIL=0** | `stdout/e2e-no-vehicle-regression.txt` |
| `python tools/e2e_ota_chain_test.py`（回归） | **PASS=16 FAIL=0** | `stdout/e2e-ota-chain-regression.txt` |

**rig 5 项测试明细**：
1. `TestRigStochasticLowS_InteropWithCloudVerifier` — rig 低-S 签名被生产 `VerifyGatewaySignature` **ALLOW**；
2. `TestRigHighS_TwinDeniedByCloudVerifier` — high-S twin 被生产 verifier **DENY**；
3. `TestRigGoldenDeterministic_ByteIdentical` — 同 key+payload → **byte-identical**；
4. `TestRigGolden_InteropWithCloudVerifier` — golden DER-hex 被生产 verifier **ALLOW** 且低-S；
5. `TestRigNineItemRegression` — **9/9**（VALID_LOW_S→ALLOW / HIGH_S→DENY / MALFORMED_DER→DENY / R_ZERO→DENY / S_ZERO→DENY / WRONG_KEY→DENY / BODY_MUTATED→DENY / NONCE_REPLAY→DENY / EXPIRED→DENY）。

## 4. Golden vectors（cross-language，供 C++ reconciliation）

固定 P-256 私钥标量 `9f8f6a9a...e7f8091a2b3c4d5e6f7a8` + 固定 canonical payload → 确定性 DER-hex 签名。
三个业务域 golden vector 的具体值见 `artifacts/rig_golden_vectors.json`（digital-key-unlock / ota-manifest-fetch / v2x-event-report）。
每个向量含 signing_base / digest_hex / public_key_aegis / public_key_x_hex / public_key_y_hex / signature_hex_der —— C++ gateway 仅凭这些字段即可复现同一签名（RFC 6979）。

**两份独立进程运行 byte-identical 已证明确定性**（run1 vs run2 文件逐字节相等）。

## 5. 关键 cross-language 发现（D5 触发项，供后续 card/审计）

**C++ gateway signer（`cockpit-runtime/gateway-cpp/src/gateway_signing.cpp` Windows/BCrypt 路径 与 `linux_crypto.cpp` OpenSSL 路径）均未做 low-S normalization**：
- 它们直接对 BCryptSignHash raw (r, s) 或 `ECDSA_do_sign` 输出做 DER，不检查 `s <= n/2`。ECDSA 随机签名约 50% 概率产生 high-S。
- 而生产 Cloud verifier（P0-6 已硬化）**强制 low-S、high-S 一律 DENY**。
- 后果：**C++ gateway 的签名会间歇（约一半）被 Cloud API 拒绝**，这是现存真实跨语言缺陷。

本 rig 提供了：Go 侧的可复现 low-S golden vectors（本卡已完成）+ 生产 verifier 互通证明。**C++ 侧 low-S normalization 修复**属于 D5 "先修 signer" 的后续动作，超出本卡（本卡为"工具 + 向量 + 互通证明"），已登记为待办，建议独立 FIX 卡（FIX-GATEWAY-CPP-LOWS-01），并可用本 rig 的 golden vector 做回归断言。

## 6. D8 判据核对（保持诚实）

| 判据 | 是否满足 | 说明 |
|---|---|---|
| ①正式 ingress | N/A（本卡是测试 rig/工具，非生产链路） | 不适用生产环路判据 |
| ②非测试调用链 | PARTIAL | CLI 是正式工具；P0-9/10 生产 E2E 尚未接线（待 P0-9/10） |
| ③真实 compose | YES（docker 全栈） | 回归在 running stack 实跑 |
| ④-⑫ | N/A（本卡不改变生产 state/evidence/anchor/settlement） | 见 P0-9/10/11 卡 |

**结论**：本卡交付 = **可复现 golden vectors + 与生产 verifier 互通 + 9 项回归不降级**。全链 `CLOSED` 仍待 P0-9/10（真正 gateway-signed E2E 用本 rig）+ FINAL 闭环审计。

## 7. 提交

- `feat(gateway-sign-rig): gateway signing rig (low-S + RFC6979 golden vectors, production-verifier interop)`（新增 rig 包 + CLI + test）
- `docs(evidence): RIG-GATEWAY-SIG seven-piece evidence + final-report`（本 evidence 目录）
