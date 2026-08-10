# RM2-08D FINAL REPORT — Local anti-replay / slot consumption / persistent state

> 日期: 2026-08-10 | 作者: backend-dev | 类型: 实现交付
> 权威卡: kanban RM2-08D (running, backend-dev) | 细化: RM2_P2_SEQUENCING_FULL_CLOSURE §3 08D
> 父卡: RM2-08C (done, C++ Gateway Offline DK Verifier)

## 结论

**RM2-08D LOCAL ANTI-REPLAY / SLOT CONSUMPTION / PERSISTENT STATE = IMPLEMENTED_VERIFIED**

RM2-08C 交付了纯函数判定 + 内存 ConsumptionLedger 接口 + GatewayReceipt，明确"durable
crash-safe persistent storage 属 08D"。本卡把该内存账本替换为**耐用、崩溃安全、脱离依赖的
本地持久化存储**：已消费 slot (lease, sequence) 与最高已消费 counter 落盘，Gateway 重启/
崩溃后 anti-replay / counter-rollback 依旧拒绝（§3 "persist consumed state / reject replay"，
D2 §64）。纯离线路路径不依赖 Cloud API / Redis / MySQL / Besu RPC（D2 §60）。

## 范围与授权边界（fail-closed 声明）

- 授权: kanban RM2-08D 由 team-lead 派发 (running 卡, assignee=backend-dev)，父 RM2-08C done，
  dispatcher 门禁（status=ready + task_spec_frozen + deps done + gate_authorized）满足。
- **本卡交付**（按 §3 08D + 08C final-report "08D durable crash-safe persistent storage"）：
  - ConsumptionStore：原子快照文件（temp + fsync + 原子 rename）+ SHA-256 完整性脚注；
    缺失文件=空账本（全新），损坏/截断/版本漂移→load 一定 ok=false（fail-closed，绝不
    静默清空导致 replay 保护失效）。
  - consume_persist()：verify（冻结 8 步纯函数）→ ALLOW → mark_consumed → 原子落盘；落盘
    失败→不授予本次使用（persisted=false）。
  - 新 ctest `consumption_store` + 并入 aegisdrive_gateway 生产主 target。
- **明确不做（留给后续卡，本卡不宣称完成）**：
  - 08E DeviceReceipt + 双回执
  - 08F Reconnect Reconciliation（重联对账）
  - 08G Security / crash / rollback / replay testing（独立审计卡）
  - 精确 HTTP route / 运行时挂接点（08H 全链路 E2E）

## 新增 / 修改文件

| 文件 | 说明 |
|------|------|
| include/.../consumption_store.hpp | ConsumptionStore / LoadResult / ConsumeOutcome / consume_persist 契约 |
| src/consumption_store.cpp | 原子快照持久化 + SHA-256 完整性脚注 + fail-closed load + consume_persist |
| tests/test_consumption_store.cpp | 真实磁盘文件测试（fresh / round-trip / restart / overwrite / tamper / truncate / version-drift / replay-after-restart / write-fail） |
| CMakeLists.txt | 主 target 加 consumption_store.cpp；新增 consumption_store 测试 + ctest 注册 |
| src/ecdsa_p256_verify.cpp | **real-defect fix**：补充缺失 `#include <cstdint>`（见"真实发现"） |

## 验证（全部正式命令，g++ 15.2 + CMake 3.x MinGW，Release）

1. 全新 configure + build（build-rm2-08d，5 个 offline/consumption 测试可执行 + 12 个测试
   exe 全部链接成功 + aegisdrive_gateway 生产主程序链接成功）
2. `ctest --test-dir build-rm2-08d --output-on-failure` → **5/5 PASS / 0 FAIL**, CTEST_EXIT=0：
   - ecdsa_p256_verify PASS（5.57s）
   - offline_dk_verifier PASS（协议向量 digest 跨语言一致性）
   - offline_dk_decision PASS（冻结 8 步判定，回归无破坏）
   - offline_dk_receipt PASS（GatewayReceipt）
   - **consumption_store PASS（7.41s，新增）**
3. consumption_store 测试覆盖（全部真实文件 I/O）：
   - 全新 store（文件缺失）→ 空账本 ok=true
   - save→load round-trip（counter + 3 个 marker 完整保留）
   - **进程重启**：新 store 实例读同一文件 → 相同 anti-replay 状态
   - 原子覆盖（更大快照替换更小快照）干净
   - 篡改 payload 一个字节 → load ok=false（integrity mismatch，fail-closed）
   - 截断 footer → load ok=false（fail-closed）
   - 版本漂移 → load ok=false（fail-closed）
   - consume_persist：ALLOW → persisted=true + 落盘 marker；**重启后同 slot 重放被拒绝**
   - 无法写入的目录 → persisted=false（fail-closed，不授予）

## 如实记录的真实发现（fail-closed）

1. **ecdsa_p256_verify.cpp 缺少 `#include <cstdint>`（real-defect，本卡修复）**：
   RM2-08C 模块 `using Limb = std::uint64_t;` 但该 .cpp 只 `#include <cstring>`，未含
   `<cstdint>`。在 MSVC 下自洽编译通过（MSVC 经传递头补齐）；本卡用 g++ 15.2 全新构建时
   报 `'uint64_t' in namespace 'std' does not name a type`。这是 08C 声明"跨平台 (MSVC + g++)"
   与实现不符的真实缺陷。本卡按要求修复根因（补充一行 include，不改任何加密逻辑），使
   g++ 与 MSVC 双平台一致可构建 —— 这是让 08D 依赖链（我的 store 链接 ecdsa_p256_verify）
   能构建的必要修复。已回归验证 08C 的 ecdsa_p256_verify / offline_dk_* 测试全部通过。
2. **持久化与"冻结 reason code"耦合考量**：为不破坏 frozen reason-code 协议契约，落盘失败
   不新造协议 reason；consume_persist 用 `persisted=false`（应用层信号）表达"纯判定 ALLOW 但
   未持久化即不授予"，并保留纯判定的冻结 reason（含 ALLOW）。08H 接线时据此执行 fail-closed。
3. **性能**：ConsumptionStore 只在消费时全量快照落盘（每次消费 O(N) marker 写回），车企场景
   slot 数有限、频率低，可接受；若需高频/大账本，可后续在 08G/08H 评估增量日志（不在本卡范围）。

## 验收门禁对照

- 范围来源 = 授权任务卡 RM2-08D + §3 08D + 08C final-report 的 08D 边界（非猜测）✓
- 正式构建 + ctest 5/5 PASS（含新增 consumption_store）✓
- 生产主 target 并入 consumption_store.cpp 链接成功 ✓
- 真实磁盘文件验证（fresh/restart/tamper/truncate/version/replay/write-fail）✓
- fail-closed：损坏 store 绝不静默清空 ✓
- 未宣称 08E/08F/08G/08H 完成（明确边界）✓
- clean 提交：仅 5 个文件（3 新 + 2 改），build 产物不入库 ✓
