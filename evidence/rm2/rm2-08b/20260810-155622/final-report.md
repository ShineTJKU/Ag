# RM2-08B FINAL REPORT — Go ReferenceOfflineGateway（协议向量 + 服务端开发）

> 日期: 2026-08-10 | 作者: backend-dev | 类型: 实现交付
> 权威卡: kanban RM2-08B（running, backend-dev）| 细化: RM2_P2_SEQUENCING_FULL_CLOSURE §3 08B
> 父卡: RM2-08A（done，up90 数据模型 + offline-lease/issue 签发接口）

## 结论

**RM2-08B GO REFERENCE OFFLINE GATEWAY = IMPLEMENTED_VERIFIED（协议向量 + 服务端开发）**

本卡交付 Go ReferenceOfflineGateway 的协议向量 + 服务端开发，作为 C++ Gateway Offline DK
Verifier（08C）须在交叉语言一致性上对齐的**参考实现**（Decision I：Go 可为 reference
simulator，不得据此宣称车端完成）。

---

## 范围（授权与边界声明）

- 授权: kanban RM2-08B 已被 team-lead 派发（dispatcher gate：gate_authorized=true），assignee=backend-dev，
  本会话在 running 任务卡上开发。范围依据是 RATIFIED 的 RM2_P2_SEQUENCING_FULL_CLOSURE §3 08B
  与 RM2_P2_SCOPE_DECISIONS H/I，以及父卡 RM2-08A 的 production-callers 注记（"08B 读取 lease
  绑定字段 + checkpoint 重验"）。
- **明确不做（留给后续子卡）**：
  - 08C C++ Gateway Offline DK Verifier（生产车端验证器，本卡不实现、不宣称完成）
  - 08D 本地 anti-replay / slot consumption / persistent state（C++ 本地持久化）
  - 08E DeviceReceipt + GatewayReceipt（双回执）
  - 08F Reconnect Reconciliation（重联对账）
  - 08H 全链路 E2E + Settlement

## 变更文件（本卡新增，全部在新路径，未触碰既有文件）

| 文件 | 说明 |
|------|------|
| apps/cloud-api-go/internal/application/digitalkeyoffline/reference_gateway.go | 参考验证器（Lease / OfflineUseRequest / ConsumptionLedger / Verifier / VerifyOfflineUse / MarkConsumed），冻结 reason code 协议契约 |
| apps/cloud-api-go/internal/application/digitalkeyoffline/signature.go | 请求签名方案（canonical digest + DER low-S ECDSA P-256，high-S 强制 DENY） |
| apps/cloud-api-go/internal/application/digitalkeyoffline/reference_gateway_test.go | 参考决策单测（happy + 每个 DENY 条件 + high-S + slot replay/counter rollback） |
| apps/cloud-api-go/internal/application/digitalkeyoffline/protocol_vector_test.go | 协议向量（确定性签名 digest golden + 决策冻结向量） |
| apps/cloud-api-go/internal/application/digitalkeyofflinesvc/service.go | 服务端开发：从 offline_dk_leases 读 lease 绑定字段 + checkpoint，跑参考决策（read-only，不落槽） |
| apps/cloud-api-go/internal/application/digitalkeyofflinesvc/service_integration_test.go | real-DB 集成测试（//go:build integration） |

## 参考验证语义（冻结，对应 §3 + D2 §62-64）

按序判定，任一失败即 DENY 并返回冻结 reason code（协议契约，08C 须产出相同 reason）：
1. lease status 必须 ACTIVE
2. 绑定三元组（lease_id/device/vehicle/gateway）必须匹配
3. 设备密钥可从注入的 trusted resolver 解析，请求签名用 low-S P-256 验证
   （high-S 显式 DENY；算法 allowlist 仅 P-256）
4. binding_digest 用 08A 确定性公式重算比对（checkpoint hex 规范小写）
5. request 的 authority_checkpoint 必须等于 lease 绑定 checkpoint（离线本地重验，不查云）
6. validity_start <= now <= validity_end
7. requested action 必须属于 allowed_actions
8. remaining_use_count > 0
9. counter 必须严格大于本地最高已消费 counter（防回滚/低 counter 重放），
   且 (lease, sequence) 不得已消费（防 double-consume）

## 验证（全部正式命令）

1. `go build ./...`（cloud-api-go） exit 0
2. `go vet ./internal/application/digitalkeyoffline/... ./internal/application/digitalkeyofflinesvc/...` exit 0
3. `go test ./internal/application/digitalkeyoffline/... -count=1` **18 PASS / 0 FAIL**
   （16 个参考决策用例 + 2 个协议向量；含 high-S DENY、counter rollback、slot double-consume）
4. `go test -tags=integration -run TestDigitalKeyOfflineServiceRealDB ./internal/application/digitalkeyofflinesvc/ -count=1`
   **PASS （real aegisdrive-rm2-mysql 33308，全链 up1..up90）** 49.19s
   - case1 从 offline_dk_leases 读真实 lease + 有效签名请求 -> ALLOW
   - case2 trusted resolver 无法解析设备 -> DEVICE_KEY_UNRESOLVED
   - case3 篡改请求（签名失效）-> REQ_SIGNATURE_INVALID
5. `gofmt -l` 两包输出为空（干净）

## 记录的真实发现（fail-closed，如实上报）

1. **checkpoint hex 大小写规范化（本卡修复）**：up90 的 authority_checkpoint_id 存 BINARY(32)，
   回读用 HEX() 得到大写；08A 签发时 binding_digest 用调用方传入的 checkpoint 原文（未规范化）。
   参考验证器计算 binding digest 时必须把 checkpoint hex **规范化小写**，否则 DB 回读（大写）
   与签发时（小写）会算出不一致的 digest。本卡在 reference_gateway.go 中规范化小写并在
   reason code 注释中记录；08A 签发 handler 未规范化是一个潜在隐患，建议后续卡（08C/08H）评审
   是否回填 lowercase 以统一契约（不属于 08B 范围，未改 08A 代码）。
2. **pre-existing 全量单测失败（与 RM2-08B 无关，不属本卡）**：`go test ./...` 中
   `internal/infrastructure/besu` 的 TestManifestChainIdentity / TestManifestChainIdentityFailClosed
   失败（"chain/contract identity mismatch (BLOCKED)"）。这是工作树既有的 dirty 状态 + 活 Besu
   链身份与 manifest 快照不一致导致的环境性失败，与新增的 digitalkeyoffline 包无任何代码关联；
   本卡不修改、不宣称将其修复。

## 验收门禁对照

- 范围来源 = 受控文档 §3 08B + Decision I（不是凭阶段名猜）✓
- 协议向量 = 确定性 golden 签名 digest + 决策 freeze 向量 ✓
- 服务端开发 = 读 offline_dk_leases + checkpoint 重验 + 参考决策 ✓
- real-DB 集成测试（隔离测试容器 33308）✓
- 未宣称 08C/08D/08E 完成（明确边界）✓
