# RM2-11 集成验证官只读核对报告 — 起草细化已解锁（G3 PASS），实现未授权 → 未编码
> run-id: evidence/rm2/rm2-11/20260809-220025 @2026-08-09T22:00 (+08:00)
> 角色: integrator（集成验证官） | 任务: kanban RM2-11 (assignee=integrator, status=running, 父 RM2-G3, 子 RM2-FINAL)
> 分支/HEAD: main @ 7a93fbd | 模式: 只读（未改产品源码 / 未 git 写 / 未启容器 / 未跑 DB）

## 0. 核对起点声明
- 权威范围来源: docs/project-history/RM2-ROADMAP.md（P2 表 RM2-11-PROJECTION, Gate=G5:
  "projection-worker 部署 + governance_subject_projection + API v2 + UI"）
  + docs/project-history/2026-08-09_RM2_D2_design_and_implementation_baseline.md
    （§77 Projection 正式部署 / §78 governance_subject_projection READ MODEL /
     §79-85 API v2 / §86-87 UI Panorama / §96 RM2-11A..E 拆解 / §482 G5 Platform /
     §119-120 纪律）
  + docs/project-history/RM2-00B_migration_plan.md（Projection 不占业务迁移号，
    复读机模型详见 D2 §77-78 与 MIG §二尾部）
  + evidence/rm2/rm2-g3/20260809-214759/final-report.md（G3 PASS，P2 卡解锁起草细化，
    实现仍需各自授权卡）
  + 先例: evidence/rm2/rm2-07/20260809-215630/（backend-dev 同模式 P2 占位卡只读核对 +
    PROPOSED scope，commit 7a93fbd）
- 最新 final_acceptance/evidence 核对（实施历史）:
  - evidence/rm2/rm2-g3/20260809-214759/final-report.md —— auditor 独立重放三域反馈闭环，
    verdict=PASS；§8 明确"P2 各卡（§113 前置 G3 全 PASS 后）可解锁起草细化，
    但实现仍需各自授权卡。"
  - RM2-04P/03A/05A/06C-B/06D/06E/G3 均已 DONE（kanban）。
  - RM2-07（同系列 P2）正向既成: 只读核对 + PROPOSED，未编码（commit 7a93fbd）。
- 仓库现状（实测）: 主仓库 C:\Users\29170\Desktop\AegisDrive, branch=main, HEAD=7a93fbd
  （chore(rm2-07) evidence commit）。git status 仅 untracked 证据/legacy 报告，
  未触碰 tracked 源码。未启动任何容器 / 未跑 DB / 未调用 build/test。

## 1. G3 前置门禁已满足 → 起草细化解锁
- RM2-ROADMAP P2 前言: "P2 任务卡（占位，P1 G3 PASS 后细化冻结）"。前置链 00A→00B→04→06→06C/D/E→G3 全 DONE。
- G3 报告 §8: "据此允许宣称 OTA/DK/V2X 三业务反馈闭环成立。P2 各卡可解锁起草细化，但实现仍需各自授权卡。"
- kanban RM2-11 父卡=RM2-G3（DONE）。
→ 本卡处于 **草案冻结窗口**：可产出 PROPOSED scope（companion），但 §2 判定实现仍不可编码。

## 2. 门禁裁定：RM2-11 实现仍未授权 → 本 run 不编码
### 门禁因子 A：无权威任务卡（无开发授权）
- tasks/active/ 只有 P1/P1.5 卡片（00A/00B/04/04P/06/06C-A/06C-B/06D/06E/G3），
  **无 tasks/active/RM2-11-*.md**；kanban 卡 body 仅 "P2 占位: projection-worker 正式部署 + UI。"
  —— 不含开发授权、不含允许修改路径、不含 base_commit、不含验收命令。按规则=未授权。
- 全仓 grep 无 RM2-11 权限卡（仅 ROADMAP/MIG/D2 设计文本 + 本证据新增）。
- 参照先例 RM2-07（7a93fbd）与 RM2-01/03/05：P2 占位卡无开发授权 → fail-closed 不编码。本卡同理。

### 门禁因子 B：Gate 依赖链未到 G5、且 G4 前置域未成
- RM2-ROADMAP 依赖图: `...→10→11→G6→FINAL`。RM2-11 依赖图前置 RM2-10 Propagation
  （kanban=**todo**，G4 域）；RM2-07/08/09（G4 Domain Governance：OTA advanced/离线 DK/V2X 伪名）均未完成。
- 本卡 Gate=**G5 Platform**（D2 §482: Projection/UI/fresh clone/deployment/recovery），
  需 G4 域成立 + RM2-10 前置后才可正式验收。
- RM2-07 报告同判 G4 前置未成 → 本卡（G5，更靠后）同理。

### 门禁因子 C：职责分离（本 run 未运行正式测试）
- RM2-11 交付物（§77 compose 部署 / §78 governance_subject_projection / §79-85 API v2 /
  §86-87 UI）**当前代码库均不存在**；无可验证的既有实现 → 无对应构建/单测/集成测试可运行。
- 既存 `apps/cloud-workers-go/cmd/projection-worker`（v29 FIX-PROJECTION-01 痕迹）产出
  `chain_projection_state`（up76，per-domain 事件 fold 读模型，foundation/legitimacy/v2x/digitalkey），
  **非**本卡 §78 的 `governance_subject_projection`（subject_id/control_status/identity_status/
  binding_epoch/eligibility_status/ota|dk|v2x_capability_epoch/ota|dk|v2x_trust/latest_settlement_id/
  updated_block/updated_at）。该 worker 在 main 上 tracked 但未被任何 compose service 引用
  （git grep 在 infra/docker/*.yml 无 projection-worker 匹配）→ §77 正式部署未落地。
- cloud-api-go internal/http/router.go 仅注册 `/api/v1/*`，**无 /api/v2*** 路由
  （§79-85 的 control/checkpoint/governance/authorization/operation/audit-bundle 均无）。
- console-web UI 无 Entity Panorama（§86-87 无对应视图/真值颜色状态源）。
→ 无 RM2-11 产出物可验；若未来授权实现，验收将沿用现网模式（//go:build + 真实 MySQL
  aegisdrive_rm2_test@33308 + evidence/rm2/rm2-11/<run>/ + e2e），不以静态/mock 代替。

## 3. 结论
- **G3 PASS 已解锁 RM2-11 起草细化**；但 **RM2-11 无开发授权卡、G4 前置域/RM2-10 未成立、
  Gate=G5 未到、且核心交付物（governance_subject_projection / API v2 / UI / compose 部署）尚未实现**。
  fail-closed：本 run **未创建任何 migration、未改业务代码、未改接口/协议/依赖、未提交业务代码、
  未启容器、未跑 DB**。
- 本报告 = RM2-11 read-only 核对 + PROPOSED 范围分析（companion proposed-scope.md），标记 PROPOSED/NOT_CANONICAL 不编码。
- 需要的后续治理裁决（供 team-lead/auditor）:
  1) 待 G4 域（RM2-07/08/09）+ RM2-10 Propagation 达成且授权时，细化冻结 tasks/active/RM2-11-*.md
     （含 base_commit、允许路径、验收命令、RM2-11A..E 拆解、§78 governance_subject_projection 字段契约、
     与既存 chain_projection_state/up76 的异同与去留边界）。
  2) 明确 RM2-11 不占业务迁移号（D2 §77-78 / migration plan），但 require 治理确认其
     READ MODEL 物化与既有 M1..M6 表（capability_epoch_records/heads、authority_snapshots、
     risk_snapshots、settlements 等）的读契约与刷新触发（producer 事件流/replay）边界。
  3) 澄清 RM2-11 与既存 v29 projection-worker（chain_projection_state）的关系：是对齐/替换/并存，
     避免双读模型漂移。

## 4. 证据文件
- verification-report（本文件）/ proposed-scope（companion）/ timestamp / manifest.sha256
- 未调用任何 build/test/DB（无 RM2-11 产出物，无需运行验证；职责=集成验证官只读核对 + PROPOSED）

— integrator（集成验证官） | 2026-08-09
