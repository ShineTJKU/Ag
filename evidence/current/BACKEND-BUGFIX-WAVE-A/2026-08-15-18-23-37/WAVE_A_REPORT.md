# BACKEND-BUGFIX-WAVE-A — 波次验收报告

**日期:** 2026-08-15 · **分支:** feature/backend-bugfix-wave-a（base 5e55621f）
**任务包:** tasks/active/BACKEND-BUGFIX-WAVE-A.md（commit d8ed7bee）
**验收结果:** 8/8 PASS（BUILD/VET/UNIT/HANDLERS/MIDDLEWARE/DKOPS/MIGRATIONS/TYPECHECK 全部退出码 0）

## 提交清单（8 个，自 base 起）

| commit | 内容 |
|---|---|
| d8ed7bee | task: 授权 BACKEND-BUGFIX-WAVE-A 任务包 |
| 067129e6 | fix: A01 DK-F1 leases 列名 + queryMaps 错误上抛 + DK-F11 计数 |
| e8229071 | fix: A02 OTA-F02 bind-target/release-proposals 鉴权 + execute-sim 下线 |
| 79888adc | fix: A03 EV-02 零地址 fail-closed（真实注册表地址） |
| a3a1afe9 | fix: A04 GOV-AUTHZ-01/02 RBAC + router 鉴权矩阵测试 |
| d18f171a | fix: A05 DK-F8 RowsAffected==0 → NOT_FOUND/STATE_CONFLICT |
| feefc45f | fix: A06 GOV-AUTHZ-03 JWT revoke 持久化（migration 109） |
| 33b3061c | fix: A08 FS-02/FS-06 truthful NOT_AVAILABLE |

## 逐项验收

- **A01**（runtime.go + backend_bugfix_wave_a_a01_integration_test.go）:
  CASE1 非空 lease 返回 ✓ / CASE2 断查询 → 5xx ✓ / CASE3 计数=DB 真值 ✓ / CASE4 零行诚实 EMPTY ✓
- **A02**（router.go + ota 集成测试）: bind-target/release-proposals 无 JWT → 401 ✓；
  execute-sim 不在生产 router ✓；OTA 业务场景回归 PASS ✓
- **A03**（system.go/evidence.go + a03 单测）: 零/缺地址 fail-closed（不发交易）✓；
  未触碰 ANCHORED 判定（CR-010 保留）✓
- **A04**（router.go + router_authz_matrix_test.go）: 受保护 production mutation **55 条**（49 显式
  RequirePermission + 2 Auth-only auth/logout + vehicles/register + 4 GatewaySignature），
  矩阵测试枚举 **55/55**（R1 补齐 4 条 evidence mutation），匿名 401 ✓；20 个敏感读端点
  401/403/带权限放行 ✓。
  **R1 更正（BACKEND-BUGFIX-WAVE-A-R1）**：原报告写 "53 条 mutation" 是**报告数字错误**；
  实际生产受保护 mutation = 55。本项修改为 **test completeness + evidence accuracy**
  修正，**不是生产安全修复**（生产 router 从初始 Wave-A 起即已正确保护这 4 条路由）。
- **A05**（digitalkeyopssvc + a05 集成测试）: 重复决策/撤销 → STATE_CONFLICT ✓；
  缺失对象 → NOT_FOUND ✓；竞态分类器永不静默成功 ✓
- **A06**（up109 + token_revocation.go + a06 集成测试）: 重启后撤销仍生效 ✓；
  migration 109 前置检查（runner 语义 + 全工作树 109 空闲 + live DB has_109=0）✓
- **A07**（MIGRATION_PROVENANCE_MATRIX.md）: 103–108=OWNED_BY_KERI_WORKLINE（含
  CONTENT_CONFLICT，逐分支 checksum 已比对）；60–63=历史跳号（b7c4ef14）；
  109 空闲→A06 使用。未移植/未重编号/未伪造 ✓
- **A08**（EvidenceView/DigitalKeyView）: 按钮 disabled + NOT_AVAILABLE；
  删除假成功 toast；vue-tsc 通过 ✓

## 环境备注

- 共享测试库 aegisdrive_rm2_test 在本轮被并行工作重置为 26 行（其他 worktree 的
  resetSchema 集成测试），已按审计基线恢复为 105 行（104+109）。详见矩阵 §5。
- 全仓单测中 internal/infrastructure/besu 的 TestManifestChainIdentity* 因 Besu 链
  （:8555）未运行而失败——**既有环境依赖，与本波次无关**（改动包全部 PASS）。
- 铁律遵守：未触碰 EV-03/ANCHORED 语义/VEH-F02/OTA-F04/R7 副作用/KERI/
  RootControlEpoch/EffectiveAuthority。
