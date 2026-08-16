# AegisDrive API Contract Snapshot — 长期治理基线

- 快照文件：`API_CONTRACT_SNAPSHOT_V1.json`（机器可读，CI 可 diff）
- 来源：AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1（2026-08-16，独立审计 PASS 881/881）
- 快照在全部验收修复（F-001..F-048）落地后**重建**（snapshot_digest=003be3d7...）；每路由含 schema_fingerprint（方法/路径/权限/参数/成功字段/错误码的 SHA-256 前 16 位），错误码/枚举从契约卡与实测聚合
- 基线提交：`c2b1c981`（Runtime V1）｜验收 HEAD：`80e12063` + 验收修复提交

## 部署同步（发布门禁提醒，2026-08-16）

验收修复（F-001..F-048）已提交到 `feature/backend-runtime-convergence-v1` HEAD，但**未构建/发布任何应用容器镜像**（验收为原生构建运行；应用镜像不存在，基础设施容器不涉及）。

发布时必须以 HEAD 源码重建应用镜像：

- cloud-api / workers / ingress：`docker compose -f infra/docker/docker-compose.qbft-final.yml up -d --build`（或等价构建命令）
- cloud-api-go/Dockerfile 注意：构建上下文需 `--build-context packages=packages`（go.mod replace aegisdrive/canonical 等指向 ../../packages）
- 重建后镜像应包含全部修复提交（F-001..F-048），并以 `docs/api-contract/API_CONTRACT_SNAPSHOT_V1.json` 校验运行期契约
- 已验证（2026-08-16，离线环境）：linux 交叉编译 PASS；docker build builder 阶段（修复代码编译）PASS；runtime 阶段 `apk add` 因 dl-cdn.alpinelinux.org 不可达 BLOCKED（纯环境因素）→ 镜像重建任务已登记：`tasks/active/API-ACCEPTANCE-CONTAINER-REBUILD.md`

## 发布状态链（Owner 收口 2026-08-16）

```text
SOURCE FIX                    = PASS
LINUX TARGET BUILD            = PASS
CONTAINER BUILDER STAGE       = PASS
CONTAINER RUNTIME IMAGE BUILD = PASS（runtime-v1 栈构建 v1-501fde37，含全部修复；容器 .Image 与镜像 ID 一致）
DEPLOYMENT IMAGE ACCEPTANCE   = IN_PROGRESS（cloud-api 容器行为验证 PASS：F-001/010/011/015/004；keri/projection 健康 + contract diff 待办）
PRODUCTION RELEASE READINESS  = NOT YET ACCEPTED
```

builder PASS ≠ 发布镜像 PASS。2026-08-16：镜像已重建（v1-501fde37，含修复）并真实运行，cloud-api 容器行为验证 + 镜像身份校验通过；
剩余 keri/projection 健康、contract 与快照严格 diff、证据归档见 `tasks/active/API-ACCEPTANCE-CONTAINER-REBUILD.md`。

## 规则（Contract Drift CI 门禁）

以下变化**必须**显式更新本快照（禁止 silent API drift）：

1. production route 集合变化（新增/删除/改路径）
2. request/response schema 变化
3. canonical enum 变化（状态机/错误码/权限）
4. permission / auth 要求变化

以下变化**不得**改变快照：

- 纯实现重构（不改变 HTTP 契约）

## 契约变更记录（2026-08-16 验收修复，均已在快照中体现）

| 编号 | 变化 | 说明 |
|---|---|---|
| F-003 | POST /ota/campaigns/{id}/start 无 grant → 403 BLOCKED/NO_GRANT | 冻结 CARD-04 无 READY→FAILED |
| F-004 | POST /ota/campaigns/{id}/revoke → 200 CANCELLED | 规范终态（原 REVOKED 违反 CHECK） |
| F-005 | POST /ota/campaigns/{id}/pause → 409 CAMPAIGN_STATE（非法转移） | 收敛到 otacampaignsvc.Transition |
| F-006 | POST /ota/campaigns/{id}/actions：未知 campaign → 404；状态违例 → 409 | 原 500 |
| F-008 | GET /governance/authorizations/{grantId} 修复 | 原引用不存在列 |
| F-009 | POST /governance/authorizations/{id}/revoke 支持 governance grant | 原仅绑定/旧 key-grant |
| F-010 | JWT 携带 jti；logout 后 token → 401 | 撤销机制真正生效 |
| F-011 | DISABLED 账号登录 → 403 ACCOUNT_DISABLED | 原可登录 |
| F-012 | 重复 DK ops request_id → 409 | 原 500 |
| F-013 | valid_from/valid_until 非法 RFC3339 → 400 | 原静默 NULL |
| F-015 | POST /ota/campaigns 响应 status=DRAFT | 原非规范 CREATED |
| F-039 | POST /ota/access-grants 支持 scope=KEY_DECRYPT | 打通 KeyGrant 成功路径 |
| F-048 | POST /gateways/enroll 绑定冲突门禁含 BOUND/PENDING | 原漏 DEC-07 新枚举 |

详见 `evidence/current/AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1/20260816-024500/final/FINDINGS.md`（F-001..F-049）。
