# AegisDrive ISE-R V2X-INGRESS 无线适配层边界 — 交付与验证报告

> 日期: 2026-08-09 11:56-11:58 (+08:00) | 任务: kanban t_19fe3f953c570 | 角色: chain-dev
> 分支: main @ HEAD 2a46303 | 模式: 边界声明 + 归一化 + 测试（纯新增文件，不改上层行为）
> 依据(唯一范围来源): docs/project-history/2026-08-09_trustbase_plan.md 第7步 "V2X ingress adapter boundary"
> 结论: **PASS** — V2XIngressPort / HttpV2XAdapter / ReplayVXAdapter / FuturePC5Adapter 交付；
>   正式声明 HTTP/Replay=supported simulation ingress、PC5/802.11p=external adapter boundary；
>   Replay 输入标准化 trace 六字段封闭；上层安全闭环经 worker-parse 等价 + real-Redis 往返实测未推翻。

---

## 0. 核对起点声明（团队守则 6）
- 开工先读: docs/project-history/2026-08-09_trustbase_plan.md 全篇（第7步为范围源）；
  evidence/v29/trustbase/20260809-114351/（前一步 V2X-POLICY final-report，HEAD 2a46303）。
- 授权: 本卡由 team-lead 创建，assignee=chain-dev，body 明示实现+测试+证据七件套；当前由 kanban dispatcher 认领派活。
- 分支/HEAD: main @ 2a46303；工作树仅新增 internal/v2x/ingress/ 包 + 本证据目录；未改任何被跟踪文件（g1 卫生验收后无脏改动）。

## 1. 交付物（trustbase 第7步范围）
| # | 交付物 | 路径 | 说明 |
|---|--------|------|------|
| 1 | 端口 + 归一化 | internal/v2x/ingress/port.go | V2XIngressPort 接口 + V2XMessage 归一化模型 + Normalize(入站准入) + ToEnvelopeMap/ToStreamMessage(规范 wire) + GenericIngester(内存 Publish 端口) + ErrNotSupported |
| 2 | Replay 适配器 + 标准化 trace | internal/v2x/ingress/{trace,replay_adapter}.go | TraceEntry 六字段(timestamp/sender_id/message_type/payload/signature/position)+transport binding；DecodeTrace/ValidateTraceEntry(fail-closed)；ReplayVXAdapter 按序回放 |
| 3 | HTTP 模拟适配器 | http_adapter.go | HttpV2XAdapter：承载已验签 envelope → port；SigVerified 仅此路径可置真且要求有签名 |
| 4 | PC5 外部边界 | pc5_adapter.go | FuturePC5Adapter：fail-closed 存根，Ingest 恒返 ErrNotSupported，不伪造 PHY/MAC |
| 5 | 正式边界声明 | internal/v2x/ingress/BOUNDARY.md | HTTP/Replay=supported simulation；PC5/802.11p=external adapter boundary；六字段 schema；4 条 fail-closed 不变式 |
| 6 | 测试 | *_test.go (8 文件) | 单元 17 项 + real-Redis integration 1 项，全部 PASS |
| 7 | 证据七件套 | evidence/v29/trustbase/20260809-115729/ | 本目录 |

## 2. 边界声明（任务点 2，正式声明）
- 单一权威缝(seam): `vehicle.v2x.decision`（v2x-worker 消费）。上游到达方式均为 ingress 关注点。
- HTTP / Replay = **supported simulation ingress**（开发/演示/科研）。
- PC5 / 802.11p = **external adapter boundary**：本进程不实现、且拒绝模拟 PHY/MAC 与 IEEE 1609.2 证书交换；
  FuturePC5Adapter.Ingest 恒返 ErrNotSupported（fail-closed，无验证即无决策）。
- 真实对象研究（identity/reputation/candidate aggregation/evidence/settlement）全部由既有 worker 下游承载，
  本封装只规定"规范 wire"，不重写任何上层。

## 3. Replay 输入标准化（任务点 3）
标准化 trace 为 JSON 数组，每项六字段(schema 见 BOUNDARY.md §3) + vehicle_id/gateway_id(transport binding)。
- DecodeTrace 解析 + ValidateTraceEntry 入站校验（fail-closed：缺字段/零时间戳/数组为空均拒绝，无一成功即全拒绝）。
- **IDENTITY BINDING（verify 发现后修正）**: sender_id == vehicle_id。
  worker.go parseV2XEvent(P0-1) 拒绝 payload source_id != envelope.vehicle_id；若 trace 允许两者不同，
  回放会产生 worker 拒绝的事件，破坏"上层不因 ingress 推翻"。故 schema 强制相等（真实校验驱动，非臆测）。
  关于他体观测的报告属于 candidate/support BFT 模型，不属本 ingress。

## 4. 真实验证输出（详见本目录）
| 验证 | 结果 | 证据文件 |
|------|------|----------|
| ingress 单元测试 (go test -v) | PASS 17 项 | ingress_unit_test.txt |
| real-Redis integration (AEGIS_TEST_REDIS_URL=redis://127.0.0.1:6379/0) | PASS | ingress_real_redis_test.txt |
| v2x 模块回归 | PASS(ok) | v2x_module_test.txt |
| 全模块回归 | 0 FAIL | full_module_test.txt |
| go build ./... | 0 | build_output.txt |
| go vet (default + integration tag) | clean | （见 commands） |
| gofmt -l internal/v2x/ingress/ | 空(clean) | （见 commands） |

real-Redis 说明: `ReplayVXAdapter → GenericIngester → bus.RedisStreamsBus(真 Redis 6379) → vehicle.v2x.ingress.verify.<ts>`
  往返读回后用 worker 等价 envelope 解码，断言六字段 + identity binding 存活；生产 `vehicle.v2x.decision` 未被触碰
  （专用 throwaway 流，验证后已 DEL 清理）。

## 5. worker 解析等价（上层不推翻的核心证据）
TestWorkerParseEquivalence：`ToStreamMessage` 产出的 envelope 用 worker 的 envelope/payload JSON 标签解码，
断言 vehicle_id/gateway_id/event_type/signature 以及 payload 的 source_id/message_type/payload/signature/position 全部命中，
且 source_id == envelope.vehicle_id（P0-1 绑定）。即：无论 HTTP 还是 Replay，上层 parseV2XEvent 都按原样消费。

## 6. D8 判据（12 条）不回归
- 本卡纯新增包，零改动被跟踪生产文件（无协议/迁移/合约/状态机语义变更）；全模块 go test 0 FAIL。
- 未创建 hermes-verify-*；未制造演示专用假闭环；fail-closed；PC5 未伪造 PHY/MAC。
- e2e 回归不降级：v2x 模块与全模块无 FAIL。=> D8 不回归。

## 7. 缺项 / 限制记录（fail-closed，不掩盖）
| # | 严重度 | 现象 | 说明/消除 |
|---|--------|------|-----------|
| 1 | INFO | HttpV2XAdapter 为"已验签 envelope 的承载者"声明，不重实现车辆侧 HMAC；其 SigVerified 语义由 vehicle-ingress 承担 | 边界契约如此：HTTP 验签在 vehicle-ingress，本封装只 re-admit + 复用规范 wire。正常 |
| 2 | INFO | ReplayVXAdapter.Replay 无节流/限速控制，默认顺序整批回放 | 设计语义：用于 dev/demo/research 的可控回放；并发/限速属调用方策略，不在本边界内 |
| 3 | INFO | 回放 trace 为开发/科研输入，调用方须视 trace 文件为进程内权威（等价 vehicle-ingress 信任签名 envelope） | 文档已标注 |

## 8. 结论
**PASS（诚实交付）** - V2X ingress adapter boundary 完成：
- V2XIngressPort + HttpV2XAdapter + ReplayVXAdapter + FuturePC5Adapter 齐全；正式声明落地（BOUNDARY.md）。
- Replay 标准化 trace 六字段 + transport binding 封闭；identity binding 强制 sender_id==vehicle_id（真实校验驱动修正）。
- 上层安全闭环（identity/reputation/candidate/evidence/settlement）经 worker 解析等价 + real-Redis 往返实测**未推翻**。
- 证据七件套完整落盘本目录；未创建 hermes-verify-*；无迁移/DDL；未触碰生产流。
