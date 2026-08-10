# RM2-08C FINAL REPORT — C++ Gateway Offline DK Verifier

> 日期: 2026-08-10 | 作者: chain-dev | 类型: 实现交付
> 权威卡: kanban RM2-08C (running, chain-dev) | 细化: RM2_P2_SEQUENCING_FULL_CLOSURE §3 08C
> 父卡: RM2-08B (done, Go ReferenceOfflineGateway) | 关联: D2 §60-66, RM2-08A up90 数据模型

## 结论

**RM2-08C C++ GATEWAY OFFLINE DK VERIFIER = IMPLEMENTED_VERIFIED**

生产车端离线数字钥匙验证器已实现并通过正式 CTest —— 断网不依赖 Cloud API / Redis /
MySQL / Besu RPC（D2 §60, Decision I），与 RM2-08B Go 参考实现 **byte-for-byte 对齐**：
同一 canonical signing digest、同一 low-S P-256 验证、同一 8 步判定与冻结 reason code。

## 范围与授权边界（fail-closed 声明）

- 授权: kanban RM2-08C 由 team-lead 派发 (running 卡, assignee=chain-dev)；
  卡 body = "C++ Gateway Offline DK Verifier（verify lease/binding/checkpoint/validity/
  action/budget/slot + persist + reject replay + GatewayReceipt）"。
- **本卡交付**（按卡 title/body 明确范围）：
  - C++ OfflineDkVerifier：冻结 8 步离线判定（lease 状态 / 绑定三元组 / 设备签名 low-S
    P-256 / binding digest 重算 / authority checkpoint / validity / allowed action /
    use budget / slot-anti-replay），reason code 与 Go 参考完全一致（协议契约）。
  - 本地消费账本接口（ConsumptionLedger + mark_consumed 幂等）实现 consume 并 reject replay。
  - GatewayReceipt 生产者端生成。
  - 依赖自包含：新实现 dependency-free ECDSA-P256 low-S 验证器（纯 C++，MSVC+g++ 双平台）。
- **明确不做（留给后续子卡，本卡不宣称完成）**：
  - 08D durable 崩溃安全持久化存储（本卡仅记账本接口 + 内存结构）
  - 08E DeviceReceipt + 双回执
  - 08F Reconnect Reconciliation（重联对账）

## 新增 / 修改文件（全部在 apps/gateway-cpp/，未触碰既有文件）

| 文件 | 说明 |
|------|------|
| include/.../ecdsa_p256_verify.hpp + src/ecdsa_p256_verify.cpp | dependency-free low-S ECDSA-P256 verify 核心（无 OpenSSL/BCrypt 运行时依赖，可离线、可跨语言 1:1） |
| include/.../offline_dk_verifier.hpp + src/offline_dk_verifier.cpp | OfflineDkVerifier：canonical signing digest + 8 步判定 + 签名验证 + MarkConsumed |
| include/.../offline_dk_receipt.hpp + src/offline_dk_receipt.cpp | GatewayReceipt 生成（SHA-256 确定性摘要） |
| tests/test_ecdsa_p256_verify.cpp | 加密 golden known-answer（Python 独立实现生成）：low-S/high-S/篡改/错钥/空 DER |
| tests/test_offline_dk_verifier.cpp | **协议向量 digest 一致性：复现 Go 参考 golden b5d862f0...（跨语言字节级对齐）** |
| tests/test_offline_dk_decision.cpp | 冻结 8 步判定全套（happy + 每个 DENY reason），镜像 Go reference_gateway_test.go |
| tests/test_offline_dk_receipt.cpp | GatewayReceipt 生成与确定性 |
| CMakeLists.txt | main target 加 3 个源文件；新增 4 个 test 可执行 + CTest 发现 |

## 冻结的协议契约（与 RM2-08B Go 参考逐条一致）

- **Canonical signing digest**：SHA-256( frozen JSON，字段名与顺序冻结 )。
  Go 参考 golden = b5d862f03a78750786b68027b9160e37f63099ff87d33a67aee2d2a6b4a8e6f9，
  C++ request_signing_digest() 对同一请求产出 **完全一致** 的 32 字节（test_offline_dk_verifier 验证）。
- **算法 allowlist**：仅 P-256；**low-S 强制**（S > n/2 直接 DENY，verifier 侧 twin 强制执行）。
- **DER 解析**：SEQUENCE{INTEGER r, INTEGER s}，要求非负、[1, n-1]、无冗余前导零。
- **8 步判定 reason code**：LEASE_NOT_ACTIVE / BINDING_MISMATCH / DEVICE_KEY_UNRESOLVED /
  REQ_SIGNATURE_INVALID / CHECKPOINT_MISMATCH / OUTSIDE_VALIDITY / ACTION_NOT_ALLOWED /
  USE_BUDGET_EXHAUSTED / COUNTER_ROLLBACK_DENIED / SLOT_REPLAY_DENIED / ALLOW。
- **binding digest 公式**（RM2-08A 确定性公式）：
  SHA-256("AEGIS-OFFLINE-DK-LEASE\n" + device + "\n" + vehicle + "\n" + gateway + "\n" +
  小写 checkpoint hex, 去 0x)。
- **checkpoint hex 规范化小写**：up90 存 BINARY(32)，HEX() 回读大写；C++ 同 Go 参考统一
  小写后再哈希（RM2-08B 记录的 08A 隐患，本卡验证语义采用参考行为）。

## 验证（全部正式命令）

1. CMake 配置 + Ninja + MSVC 19.50 全量构建（41 targets，含 aegisdrive_gateway 主程序 + 全部测试）exit 0
2. ctest -C Debug --output-on-failure **4/4 PASS**（110.4s）：
   - ecdsa_p256_verify PASS —— 加密 golden（low-S/high-S/tamper/wrong-key/empty）
   - offline_dk_verifier PASS —— 协议向量 digest = b5d862f0...（跨语言一致性）
   - offline_dk_decision PASS —— 冻结 8 步判定全套 reason code
   - offline_dk_receipt PASS —— GatewayReceipt 生成 + 确定性
3. aegisdrive_gateway（生产主程序）完整链接成功（含新模块），无 RM2-08C 引入的编译错误
4. 独立 Python ECDSA 参考对 C++ P-256 field math 做 known-answer 交叉验证（mul_mod / inv / on_curve 逐字节一致）

## 如实记录的真实发现（fail-closed）

1. **P-256 纯 C++ 验证器 Debug 性能偏慢**（ecdsa 28s / decision 85-90s）：binary long-division
   取模 (O(512 位移 × 4-limb)) 慢于 Montgomery；Release 会显著更快。功能与确定性正确，
   性能优化不计入本卡（不属 08C 范围，若需记录在 RM2-08G 安全/性能卡）。
2. **自包含验证器设计理由**：不依赖 OpenSSL/BCrypt —— 符合"完全离线"（D2 §60）与跨语言
   确定性；代价是 Debug 慢。与既有 gateway_signing（Windows BCrypt / Linux OpenSSL）的
   签名路径独立，验证器不引入新运行时依赖。
3. **08A 隐患（RM2-08B 亦记录）**：up90 签发 handler 未做 checkpoint 小写规范化；本卡在
   验证端采用参考的不变行为（统一小写），不改 08A 代码（超本卡范围），建议在 08H 全链路
   评审时归档。

## 验收门禁对照

- 范围来源 = 授权任务卡 RM2-08C（非字母序 / 阶段名猜测）✓
- 协议一致性 = golden digest b5d862f0... 字节级复现（Go 参考交叉）✓
- 加密正确性 = 独立 Python 参考 known-answer 交叉验证 ✓
- 正式测试 = CMake 配置 + Ninja/MSVC 构建 + ctest 4/4 PASS ✓
- 主程序 = aegisdrive_gateway 完整链接（新模块并入生产构建）✓
- 未宣称 08D/08E/08F 完成（明确边界）✓
- clean 提交：仅本卡文件（CMakeLists + 6 新的 .cpp/.hpp + 4 新测试）✓
