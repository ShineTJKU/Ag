# RM2-08B — ReferenceOfflineGateway 生产调用链（production-callers）

## 消费关系
- 08A 签发 `offline_dk_leases`（up90）; 08B 读取该表绑定字段运行参考决策。
- 08C C++ Gateway Offline DK Verifier 以 08B 的协议向量 + reason code 契约做交叉语言一致性。
- 08H 全链路 E2E 用 08B 服务端 Evaluator + 参考决策驱动 offline 判定步。

## 服务端入口（Go 库：internal/application/digitalkeyofflinesvc.Evaluator）

```
Evaluator{resolveKey: digitalkeyoffline.KeyResolver, clock}
  .Evaluate(ctx, db, in) -> digitalkeyoffline.Verdict
```
- 读取: offline_dk_leases（lease_id 匹配，含 binding_digest / HEX(authority_checkpoint_id) /
  allowed_actions JSON / validity / budget / epochs / status）
- 判定: digitalkeyoffline.NewVerifier(resolveKey).VerifyOfflineUse(lease, req, nil, now)
- **read-only**：不 INSERT offline_dk_use_slots、不生成回执（08D/08E 范围）。
- fail-closed：db nil / lease 缺失 / resolver 无法解析 -> DENY（不同 reason code）。

## 密钥解析边界的诚实声明
offline 决策在车端不依赖 Cloud，设备密钥由 C++ 侧从本地凭证解析（08C）。云端 Evaluator 的
resolveKey 由调用方注入（E2E/审计方提供 trusted key source）；本服务绝不接受自报公钥当作生产权威，
resolver 无法解析即 DENY（DEVICE_KEY_UNRESOLVED）。因此该服务定位是 reference / replay /
auditor 重放面，不是生产 offline 授权入口。
