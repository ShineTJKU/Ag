# RM2-08E FINAL REPORT — DeviceReceipt + GatewayReceipt (Dual Receipt)

> 日期: 2026-08-10 | 作者: backend-dev | 类型: 实现交付
> 权威卡: kanban RM2-08E (running, backend-dev) | 细化: RM2_P2_SEQUENCING_FULL_CLOSURE §3 08E
> 父卡: RM2-08D (done) | 关联: RTM R610, RM2_P2_SCOPE_DECISIONS Offline DK, RM2-D2 §65
> 提交: (commit added after this report; see git-head)

## 结论

**RM2-08E DEVICE RECEIPT + GATEWAY RECEIPT (DUAL RECEIPT) = IMPLEMENTED_VERIFIED**

RM2-08C 已交付 C++ GatewayReceipt 生产者端。本卡补齐**双回执**的另一半 —— DeviceReceipt
（车端签名的离线使用回执）—— 以及**双回执配对验证**（pair_receipts），形成 RM2-D2 §65 /
RTM R610 的 reconciliation seed：**冲突（双方事实不一致）→ DISPUTED，绝不自动 SETTLED_SUCCESS**。
Go reference + 服务器（Go 侧 reconciliation 所在）与 C++ 生产（车端 Gateway 所在）双侧
byte-for-byte 对齐。

## 范围与授权边界（fail-closed 声明）

- 授权: kanban RM2-08E 由 team-lead 派发 (running 卡, assignee=backend-dev)，
  dispatcher 门禁（status=ready + task_spec_frozen + deps done + gate_authorized）满足。
- **本卡交付**（按卡 title "DeviceReceipt + GatewayReceipt" + R610 + D2 §65 + Decision I）：
  - **GatewayReceipt (Go mirror)**：生成器与 C++（08C）canonical 串字节一致，
    Go 侧可重算回执 digest（双回执配对/reconciliation 侧所需）。
  - **DeviceReceipt (Go reference + C++)**：车端签名回执。设备用其 low-S ECDSA-P256
    私钥对固定 canonical JSON 签名；验证端（Go reference / C++ Gateway）用设备公钥
    校验（P-256 allowlist、low-S 强制、high-S DENY —— 与离线请求签名同一严格姿态）。
  - **pair_receipts (Go + C++)**：双回执交叉校验。验设备签名 → 验 gateway digest → 校验
    两回执使用事实一致 → MATCHED / MISMATCHED。MISMATCHED 即 08F reconnection
    reconciliation 标 DISPUTED 的种子（R610：冲突不自动 SETTLED_SUCCESS）。
  - **跨语言 conformance**：固定 DeviceReceipt 的 canonical JSON sha-256 = Go golden
    `ad8b158f...`，C++ 复现一致；C++ 可用 Go 产出的 low-S DER 签名验真（字节级互通）。
- **明确不做（留给后续卡）**：
  - 08F Reconnect Reconciliation **worker**（持久化 DISPUTED/RECONCILED 到 operation DB）——
    本卡只交付配对判定与冲突种子。
  - 08G Security / crash / rollback / replay testing（独立审计卡）。
  - 08H 全链路 E2E + Settlement（online issue→离线→reconnect→Evidence→Settlement）。

## 新增 / 修改文件

| 文件 | 说明 |
|------|------|
| apps/cloud-api-go/internal/application/digitalkeyoffline/receipt.go (new) | Go 双回执模型：GatewayReceipt / DeviceReceipt / GatewayReceiptCanonical / GenerateGatewayReceipt / DeviceReceiptSigningDigest / SignDeviceReceipt / VerifyDeviceReceipt / ReceiptFactFieldsAreEqual / PairReceipts |
| apps/cloud-api-go/internal/application/digitalkeyoffline/receipt_sig.go (new) | low-S ECDSA-P256 签名 + 严格验证助手（signLowS / VerifyDERLowS），与既有 VerifyOfflineRequestSignature 同一姿态 |
| apps/cloud-api-go/internal/application/digitalkeyoffline/receipt_test.go (new) | 8 个 Go 单元测试（determinism / sign-verify roundtrip / tamper / wrong-key / high-S DENY / golden digest / pair MATCHED / MISMATCHED / PairDeviceBad / PairGatewayBad） |
| apps/gateway-cpp/include/aegisdrive_gateway/offline_dk_receipt.hpp (mod) | 新增 DeviceReceipt 结构 + device_receipt_canonical_json / device_receipt_digest_hex / verify_device_receipt / pair_receipts / device_gateway_facts_agree + pair reason 常量 |
| apps/gateway-cpp/src/offline_dk_receipt.cpp (mod) | 实现 DeviceReceipt canonical JSON（byte 对齐 Go）/ digest / verify（low-S P-256）/ pair_receipts / gateway canonical from struct |
| apps/gateway-cpp/tests/test_offline_dk_receipt.cpp (mod) | 新增跨语言 digest conformance、C++ 验证 Go 签名、tamper/absent fail-closed、pair MATCHED/MISMATCHED/Bad |

## 跨语言 conformance 向量（冻结）

固定 DeviceReceipt（fields: DV-0123456789abcdef / DEV-E / L-08E-1 / VEH-E / GW-E /
UNLOCK / seq 3 / counter 7 / ALLOW / 1786363200）：

- canonical JSON: `{"receipt_id":"DV-0123456789abcdef","device_id":"DEV-E",...}`
- sha-256 digest (Go golden AND C++ 一致): `ad8b158f4b8e3bec3c85acca4f53497b6ffafced17239084f92cee1527bb50a8`
- Go 用设备私钥产出的 low-S DER 签名可被 C++ `verify_device_receipt` 验真（字节级互通）。

## 验证（全部正式命令）

1. Go: `go build ./internal/application/digitalkeyoffline/ ./internal/application/digitalkeyofflinesvc/` → exit 0
2. Go: `go vet` 同两包 → exit 0
3. Go: `go test ./internal/application/digitalkeyoffline/ -v` → 全部 PASS
   （含既有 reference 测试 + 8 个新 receipt 测试）
4. C++: `cmake -S . -B build-rm2-08e` (g++ 15.2 Release, MinGW Makefiles) → configure exit 0
5. C++: `cmake --build build-rm2-08e` → exit 0（含 aegisdrive_gateway 生产主程序链接）
6. C++: `ctest --test-dir build-rm2-08e --output-on-failure` → **5/5 PASS / 0 FAIL**
   （ecdsa_p256_verify / offline_dk_verifier / offline_dk_decision / offline_dk_receipt / consumption_store）

## 如实记录的真实发现（fail-closed）

1. **MSYS UCRT64 DLL 路径（环境，非代码缺陷）**：全新 build-rm2-08e 目录产出的测试 exe
   在 PATH 不含 `C:\msys64\ucrt64\bin` 时直接运行会报 `0xc0000139`（DLL/入口点找不到）。
   这是 MSYS 运行库解析的环境问题（08D evidence 亦依赖 MSYS 环境跑 ctest），将 MSYS PATH
   前置后 ctest 5/5 PASS。所有已建 exe 均为同一行为，与 RM2-08E 改动无关。
2. **跨语言 canonical JSON 需 byte-for-byte**：DeviceReceipt 的 signing digest 依赖 Go
   `encoding/json` 的"字段顺序 + 无空格"输出。C++ 端手工构造同格式（不依赖 JSON 库），
   用固定 golden `ad8b...` 锁定；若未来改协议字段，必须重新生成 golden 并同步 C++ 测试。
3. **配对判定是 reconciliation seed，不是 worker**：pair_receipts 只返回判定
   （MATCHED/MISMATCHED/Bad）；持久化 DISPUTED/RECONCILED 状态、重联触发、Evidence 生成
   属 08F worker，本卡明确不宣称完成（fail-closed 边界）。

## 验收门禁对照

- 范围来源 = 授权任务卡 RM2-08E + R610 + D2 §65 + Decision I（非字母序/阶段名猜测）✓
- 双回执（Device+Gateway）在 Go reference 与 C++ 生产双侧实现 ✓
- 跨语言 conformance：固定 digest `ad8b...` 双侧一致 + C++ 验 Go 签名 ✓
- 严格验证：P-256 allowlist / low-S 强制 / high-S DENY（Go + C++ 双侧）✓
- 冲突配对 = MISMATCHED（DISPUTED 种子，不自动 SETTLED_SUCCESS）✓
- 正式命令 + 证据归档（go build/vet/test + cmake configure/build + ctest 5/5）✓
- 未宣称 08F/08G/08H 完成（明确边界）✓
- clean 提交：仅 6 个文件（3 新 + 3 改），build 产物不入库 ✓
