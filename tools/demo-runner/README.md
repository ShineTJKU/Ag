# DEMO-RUNNER — 演示闭环工具（走同一生产路径, D7 原则）

对应 `docs/project-history/2026-08-09_trustbase_plan.md` 第 5 步。
任务: AegisTrust V2.9.2 / ISE-R 演示闭环工具。

## 原则

**只做两件事**:
1. 调 production API 发起业务（OTA 管理面 / Digital Key 管理面 / V2X 生产 bus `vehicle.v2x.decision`）。
2. 通过 operation_id / evidence_id / chain 读回真实全过程。

**输出格式**（9 段, 每步展示真实 operation_id / evidence_id / tx_hash / block / epoch）:
`REQUEST -> AUTHORIZATION -> EXECUTION -> EVIDENCE -> BESU -> SETTLEMENT -> TRANSITION -> SECOND AUTHORIZATION -> AUDIT BUNDLE`

## 硬边界（与规划 step 5 完全一致）

- **禁止**: 直插 DB / 调 internal Go package / 自造 Settlement / 改状态 / 模拟 tx receipt。
- 本工具只做 HTTP + 生产 V2X bus；所有 stage 值取自真实返回 / 真实链读回。
- 生产路径未真实到达的 stage 渲染为 `[NOT_REACHED]`（拒绝演示专用假闭环），绝不臆造。
- 不创建 hermes-verify-*；与 `tools/e2e_*.py`（D8 判据 12 条）共用同一生产路径。

## 使用

```powershell
# 全量 8 scenario（对 DEMO_READY 的真实 demo 栈）
python tools/demo-runner/demo_runner.py

# 单 scenario
python tools/demo-runner/demo_runner.py ota-success
python tools/demo-runner/demo_runner.py digital-key-revoked
python tools/demo-runner/demo_runner.py v2x-low-reputation
```

## 固定 scenario（8 个）

| scenario | 生产路径驱动 | 真实观测到的 stage |
|---|---|---|
| `ota-success` | /ota/releases/upload -> publish -> campaigns -> start -> access-grants | REQUEST/AUTH/EXECUTION/EVIDENCE/BESU(真实 tx+block)/SECOND AUTH |
| `ota-revoked-before-accept` | 上传->publish->campaign->start->actions REVOKE（设备接受前） | REQUEST/AUTH/EXECUTION/TRANSITION(REVOKED) |
| `digital-key-valid` | POST /digital-key/authorizations（admin JWT） | REQUEST/AUTH/EXECUTION(ACTIVE)/EVIDENCE |
| `digital-key-replay` | 签名保护网关路由缺 PoP 签名 -> 401 拒绝 | EXECUTION(REJECTED)/EVIDENCE(fail-closed) |
| `digital-key-revoked` | 授权创建 -> revoke -> readback | REQUEST/AUTH/EXECUTION(ACTIVE)/TRANSITION(REVOKED)/EVIDENCE |
| `v2x-trusted` | XADD vehicle.v2x.decision（正事件 CAM） | REQUEST/AUTH/EXECUTION(ACTIVE_WITH_MONITORING) |
| `v2x-low-reputation` | XADD 3x spoofing severe 事件 | REQUEST/AUTH/EXECUTION/TRANSITION(ISOLATED)/SECOND AUTH |
| `v2x-malicious-feedback` | XADD spoofing + 伪造 source_id | REQUEST/AUTH/EXECUTION(REJECTED)/EVIDENCE/TRANSITION |

**诚实性说明（fail-closed, 不制造假闭环）**:
- SETTLEMENT / 完整 AUDIT-BUNDLE 结算链的生产路径在当前栈上仅由 `POST /evidence/events`
  （网关 PoP 签名, 需已登记网关私钥）+ 部署的 evidence->anchor->settlement-feedback worker 实现。
- 本工具不持有/不使用网关 PoP 私钥（私钥不入库、不提交），故演示均走 admin JWT + 生产 V2X bus，
  对网关签名保护入口不做伪造；凡仅能由注入方式（内部 Go 包 / 直插 DB）凑齐的 stage 一律 `[NOT_REACHED]`。
- 这是设计取舍：宁可诚实标注 NOT_REACHED，也不制造演示专用假闭环（规划硬边界）。

## 关联

- 规划: `docs/project-history/2026-08-09_trustbase_plan.md` step 5
- 验收脚本（同一生产路径）: `tools/e2e_ota_chain_test.py` / `e2e_dk_chain_test.py` / `e2e_v2x_chain_test.py`
- 环境重置+seed: `tools/environment/reset_demo_environment.ps1` / `seed_demo.py`