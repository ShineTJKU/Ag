# CR-13 T4 Vehicle Lifecycle（车辆生命周期分离新建）

| 字段 | 值 |
|------|-----|
| 状态 | SUBMITTED（待逐项评审授权） |
| 提交人 | 收敛 Agent（依据 CR-009 授权拆分） |
| 授权日期 | （待拍板） |
| 关联 | CR-009（AUTHORIZED）· 规范 §7 T4 · 协议 T4 |

## 1. 变更原因

runtime_status_contract §7/§9 覆盖 binding/enrollment，但 vehicles.status 被强制 ACTIVE（VEH-F02）、DDL 默认 ACTIVE（VEH-F08）、BOUND token 语义反转（契约 pre-ACTIVE vs 代码 post-ACTIVE）、单字段多义（inventory + 授权前提）——inventory 状态被当作信任/授权信号。

## 2. 当前问题

规范 §18 T4 矩阵 5 项 + §7.8 负向 6 项（registration+binding pending / chain down / runtime down / legacy ACTIVE 不得授权 / ambiguous BOUND / revoked binding）

## 3. 受影响范围

- VEH-F02：enroll 强制 vehicle ACTIVE（无 receipt）
- VEH-F08：DDL 默认 ACTIVE（潜在陷阱）
- BOUND token 反转（SV-09）
- vehicles.status 被 governance authorize 用作前提（inventory 状态越权）

## 4. 不受影响范围

- KERI 工作线（只消费 frozen output）；
- 本 CR 为协议冻结（Wave 0），不实现生产代码；
- 纯实现缺陷（规范 §11 IMPLEMENTATION_DEFECT_ONLY）不在本 CR 定义语义，由 Wave 1 任务包执行。

## 5. 设计决策

CREATE NEW：`docs/protocols/VEHICLE_LIFECYCLE_V1.md`；AMEND `docs/protocols/runtime_status_contract.md`（收窄 Vehicle inventory 所有权，保留 Gateway Binding 受控语义）

## 6. 公共接口变化

1. 三轴正交：VehicleInventoryState（REGISTERED/SUSPENDED/DECOMMISSIONED，禁止 ACTIVE）/ GatewayBindingState（UNBOUND/PENDING_RECEIPT/ACTIVE/FAILED/REVOKED/UNKNOWN）/ RuntimeAvailability（AVAILABLE/UNAVAILABLE/UNKNOWN）（§7.2）
2. Explicit Separation：inventory != binding != runtime != identity != effective authority（§7.3）
3. Canonical writers 表（§7.4）；enrollment handler 禁止写 ACTIVE
4. BOUND → DEPRECATED_AMBIGUOUS；迁移必须 PROVEN/AMBIGUOUS 分类（§7.5/§13）

## 7. 状态机变化

见 §6 与规范对应章节 transition/finality 定义；非法转换返回 STATE_CONFLICT / FAILED / BLOCKED，禁止静默。

## 8. 失败语义

按规范对应章节 failure semantics 表；关键副作用禁止静默失败（GI-05）。

## 9. 实现文件范围（Wave 0 仅文档）

Vehicle360/API 分字段暴露 inventory_state/binding_state/runtime_availability/identity_state；禁止 vehicle.status=ACTIVE 全局结论（§7.6/§14.2）

## 10. 测试要求（Wave 0 验收）

```text
docs/protocols/VEHICLE_LIFECYCLE_V1.md（新建）
docs/protocols/runtime_status_contract.md（收窄）
```

## 11. 证据要求

```text
evidence/current/CR-13-<TASK>/<timestamp>/
  git_status.txt / git_log.txt / changed_paths.txt
  contract_revision.md            # 契约修订 diff + 版本
  acceptance_matrix.md            # 规范 §18 对应矩阵逐项
  manifest.sha256
```

## 12. 回滚方案

Wave 0 仅改文档，git revert 可回滚；数据迁移遵循 NO_BLIND_REWRITE（规范 §13）。

## 13. 授权状态

NOT AUTHORIZED — 待逐项评审拍板

授权人（收敛 Agent / 人工）签名与日期：____