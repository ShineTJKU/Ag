# production-callers.md — RM2-08C C++ Offline DK Verifier 调用方与集成点

## 生产调用方（谁调用 / 谁来消费）

1. **C++ Gateway（apps/gateway-cpp/aegisdrive_gateway 主程序）**
   - 生产调用位置：离线判定入口（断网时，Gateway 在车端本地加载 offline_dk_leases 相关字段，
     构造 OfflineLease + OfflineUseRequest，调用 OfflineDkVerifier::verify_offline_use）。
   - 本卡提供模块并已并入 aegisdrive_gateway 主 target（CMakeLists 加入 3 个源文件）；
     精确挂接点（HTTP route / runtime 调用）属 RM2-08H 全链路 E2E，不在本卡强制范围——
     本卡交付"可被 Gateway 调用的完整验证器"并证明其正确性与参考一致，让 08H 可直接接线。
2. **Go server-side（apps/cloud-api-go internal/application/digitalkeyofflinesvc）**
   - 08B 已实现服务端开发（读 offline_dk_leases + checkpoint 重验 + 参考决策）；
     C++ 验证器与 Go 参考通过 golden digest 交叉验证一致，因此 Go 服务端与 C++ 车端对同一
     lease/请求给出同一判定。
3. **RM2-08H Full Offline DK E2E / 08D / 08E / 08F**
   - 后续卡的接入点：08D 将 ConsumptionLedger 替换为 durable store；08E 消费 GatewayReceipt
     与 DeviceReceipt 对账；08H 将 verify_offline_use 接到真实在线签发 → 断网 → 离线使用 →
     replay 拒绝 → budget 耗尽 → 重联 → 双回执 → Evidence → Settlement 全链路。

## 信任边界与对外契约

- OfflineDkVerifier 完全自包含：不依赖 Cloud API / Redis / MySQL / Besu RPC；设备公钥由调用方
  (DeviceKeyResolver) 从本地携带凭据解析。
- 判定是纯函数/确定性：同一 (lease, req, ledger, now) 恒产生同一 verdict——审计可复现。
- 协议契约：canonical signing digest + low-S P-256 + 冻结 reason code 与 Go 参考逐字节一致。
- 所有 reason code 字符串即协议契约一部分；任何跨语言实现必须产出完全相同 reason 字符串。
