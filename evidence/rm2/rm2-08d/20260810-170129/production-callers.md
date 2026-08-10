# production-callers.md — RM2-08D Local anti-replay / slot consumption / persistent state

## 谁调用 / 谁来消费（持久化接入点）

1. **C++ Gateway（apps/gateway-cpp/aegisdrive_gateway 主程序）**
   - RM2-08C 的 OfflineDkVerifier::verify_offline_use() 是纯函数（判定不落盘）。
   - RM2-08D 新增 ConsumptionStore（持久化快照）与 consume_persist()（verify→ALLOW→mark→原子落盘）。
   - 接线语义：Gateway 启动时用 ConsumptionStore::load() 打开本地持久账本；每次离线使用走
     consume_persist()，判定 ALLOW 且落盘成功才算真正消费一次。重联/重启后从盘上重建消费状态，
     replay / counter rollback 依旧拒绝（D2 64）。
   - 本卡交付"可被 Gateway 直接调用的 durable 消费入口"，精确 HTTP route / 运行时挂接点
     仍属 RM2-08H 全链路 E2E（与 08C 同约定）。
2. **RM2-08E / 08F / 08H（后续卡）**
   - 08E 消费 GatewayReceipt + DeviceReceipt：persisted_ledger 提供已消费快照供对账。
   - 08F Reconnect Reconciliation：重联对账时用盘上已消费状态比对云侧。
   - 08H 全链路 E2E 直接调 consume_persist() 完成 offline use -> replay reject -> budget exhaust。

## 信任边界与对外契约

- 断网自包含：ConsumptionStore 是纯文件存储（快照 + SHA-256 完整性脚注），不依赖
  Cloud API / Redis / MySQL / Besu RPC，符合 D2 §60（完全离线）与 §3（persist consumed state）。
- 崩溃安全：save() 走 temp + fsync + 原子 rename（Windows MoveFileExW REPLACE_EXISTING /
  POSIX std::filesystem::rename），进程崩溃/断电不会出现撕裂文件；损坏文件 load() 一定
  ok=false（fail-closed），绝不静默清空导致 replay 保护失效。
- 冻结 reason code 不受影响：consume_persist 对纯判定失败（ALLOW/DENY reason）原样返回冻结
  reason；持久化失败通过 persisted=false 表达（应用层，非新增协议 reason）。
