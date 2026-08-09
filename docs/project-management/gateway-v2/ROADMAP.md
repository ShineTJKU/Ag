# Gateway V2 Roadmap

## 排期原则

T0 是 CR-004 获得 AUTHORIZED 且 TASK-013 base commit 冻结的日期。CR 已于 2026-08-09 授权，
工程周次仍需等待治理提交和 TASK-013 base commit 冻结后开始。

| 相对周次 | 里程碑 | 任务 | 主要输出 | Gate |
|----------|--------|------|----------|------|
| T-1 | 规划与授权 | TASK-021 / CR-004 | 项目包、设计评审、授权结论 | G0 |
| W1–W2 | M1 Foundation | TASK-013 | protocol、service、journal、readiness | G1 |
| W3–W4 | M2 Authority | TASK-014 | Permit、KERI、hard gates | G2 |
| W5–W7 | M3 OTA | TASK-015 | 三 Gate、A/B、attestation | G3-OTA |
| W8–W9 | M4 Digital Key | TASK-016 | online/offline、receipts | G3-DK |
| W10–W11 | M5 V2X | TASK-017 | pseudonym/candidate/trust | G3-V2X |
| W12–W13 | M6 Feedback | TASK-018 | 三域 evidence→transition | G4 |
| W14–W15 | M7 AAOS | TASK-019 | VHAL、车机、真实时间线 | G5 |
| W16 | M8 System Acceptance | TASK-020 | attack/crash/fresh-clone/cutover | G6 |

这是单实施流的基线排期，不是完成承诺。任何任务 FAIL/ERROR/BLOCKED 都停止后继里程碑。

## 可展示增量

| Demo | 最早里程碑 | 可展示内容 | 不得宣称 |
|------|------------|------------|----------|
| D0 | M1 | Gateway live/ready、operation journal、空投影 | AegisTrust 授权已完成 |
| D1 | M2 | 签名操作、KERI rotation/fork、Permit ALLOW/DENY | 车辆业务闭环完成 |
| D2 | M3 | OTA 下载→Gate B/C→A/B slot→attestation | 已 anchor/settled，除非有真实回执 |
| D3 | M5 | OTA/DK/V2X 正负向车辆侧流程 | 三域反馈闭环，除非 M6 完成 |
| D4 | M6 | operation 到 transition、next auth 改变 | AAOS 产品体验完成 |
| D5 | M7 | AAOS 全流程展示 | 量产就绪 |
| D6 | M8 | 完整验收演示与审计包 | ACCEPTED，除非独立审计通过 |

## 关键路径

```text
CR-004 → TASK-013 → 014 → 015 → 016 → 017 → 018 → 019 → 020
```

KERI、Cloud AuthorityRuntime、QBFT/anchor、Android SDK/AAOS 镜像是关键外部依赖；任一未准备会影响关键路径。

## 里程碑评审输出

每个里程碑必须产生：任务状态、验收结果、证据链接、未关闭缺陷、风险变化、下一任务 base commit、
是否进入下一 Gate 的明确结论。
