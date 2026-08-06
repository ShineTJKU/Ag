# WP1 公共身份底座 —— 最终报告（AegisTrust V2.9.1）

> 角色：backend-dev | 模式：实现 | 分支：main
> 任务：t_e88940c6（WP1 公共身份底座）| 上游：G0 Gate t_ee73a7ce PASS（"Downstream WP1 unlocked"）
> 依据：SOP aegistrust-v29-remodel；权威文档 V2.9.1 §5.8 / §6.3 / §6.5 / §6.8 / §3.3 / §53.3 / §62 Slice A

---

## 0. 核对起点声明（范围 + 授权）

- 授权链：WP0 差距审计(t_0a2857df) → G0 Gate(t_ee73a7ce, PASS "Downstream WP1 unlocked")
  → 本卡 t_e88940c6（backend-dev，实现授权存在于任务卡 body）。
- 权威范围来源：V2.9.1 主文档（264,599B，9,991 行）§62 Slice A 验收点、
  gap-matrix 能力行 1/6/7、workbreakdown plan（2026-08-07_v29_workbreakdown_plan.md）治理预批准。
- 已读前置证据：evidence/v29/wp0/20260807-020547/（gap-matrix + final-report）；
  evidence/v29/gate-approval.md（G0 PASS）。
- 任务卡明确指向的**预批准**：
  - A3 KERI 适配策略（workbreakdown plan §3 治理预批准行 3）：
    "KeriKeyStateRef 先按文档 §5.8 实现为状态引用对象（不引入完整 KEL 重放）"。
  - A1 迁移号（workbreakdown plan §3 治理预批准行 1）："本改造新迁移 up68+ 由 team-lead 分配并登记"，
    任务卡 body 明确 "迁移按预批准 A1（up68）"。

## 1. 交付内容

### 1.1 新 Go 包 packages/identityfoundation（纯确定性状态机库，无 DB/链耦合）
按 §62 Slice A 补齐 V2.9.1 规范对象（gap-matrix 能力行 1/6/7 的缺失项清零）：

| 对象 | 规范章节 | 文件 | 关键不变量 |
|---|---|---|---|
| KeriKeyStateRef | §5.8（A3 KERI 状态引用策略） | kerikeystate.go | PROPOSED→KERI_VERIFIED→FINALIZED；CONFLICTED/SUPERSEDED 不可用于新建投影（AD-01/AD-09）；state_ref_hash 仅引用受信校验状态 |
| GovernanceProjection | §3.3 + §5.9 M5 + AD-05/06 | governance.go | 必须引用唯一终局 KeriKeyStateRef（AD-05）；FINALIZED 才可被 Binding 消费（AD-06）；Supersede 独立替换 Binding（Slice A 点2） |
| RootControlEpoch / DomainGovernanceEpoch / DomainDependencyRef | §6.3 | epoch.go | 域局部/共享绑定/根控制分叉/组织资格撤销的传播规则；历史 Settlement 引用当时版本 |
| DomainCapabilityEpoch / DomainUseKeyEpoch | §6.5 | capability.go | 权限与用途密钥分离；激活 7 条件（Keri VERIFIED + Projection FINALIZED + Binding ACTIVE + scope + policy + 无阻塞 restriction + 批准）；CapabilityEpoch 独立（Slice A 点3） |
| EffectiveAuthoritySnapshot | §6.8 | snapshot.go | 确定性 snapshot_hash + Verify()；撤销→DENY、域冻结→FREEZE、控制链断裂→DENY（fail-closed；Slice A 点4） |
| FoundationStore / ChainEvent | §53.3 | store.go | MySQL 仅存链事件消费后的查询投影；无直接"set status"写入（Slice A 点5） |

### 1.2 迁移 up68（apps/cloud-api-go，迁移链 1..59∪63..68；60-63 仍预留）
- 注册 `{Version: 68, Name: "create_identity_foundation_projection_tables", Up: up68}`（up68 位于 up67 之后）。
- up68 DDL：foundation_chain_events + 7 张对象投影表（keri_key_state_refs / governance_projections /
  root_control_epochs / domain_governance_epochs / domain_capability_epochs / domain_use_key_epochs /
  effective_authority_snapshots），每张表带 chain_tx_hash 等链事件来源列（§53.3 投影语义）。
- 静态测试：TestUp68Registered + TestUp68CreatesIdentityFoundationProjectionTables。
- 真实 DB 集成测试：TestUp68RealDB（`//go:build integration`），对隔离测试 MySQL
  （aegisdrive-rm2-mysql :33308, aegisdrive_rm2_test）跑全链 + 断言 8 表 + chain_tx_hash 列 + schema_migrations 记录 + 幂等重跑。

## 2. 验证结果（正式命令，全部 exit=0）

见 stdout/：
- packages/identityfoundation `go test -v ./...`：**6/6 PASS**
  （TestSliceA1/A2/A3/A4/A5 + TestInvariants_ADCoupling）；`go build`、`go vet` 均 exit=0。
- apps/cloud-api-go migrations 静态 `go test -run TestUp68 -v`：**2/2 PASS**；
  全包 `go test ./internal/infrastructure/migrations/`：PASS。
- 真实 DB `go test -tags=integration -run TestUp68RealDB -v`：**PASS（19.69s）**，
  全链 up1→up68 应用到隔离 MySQL，幂等重跑通过。

env 注：AEGIS_BOOTSTRAP_ADMIN_PASSWORD 需先设（up22 种子管理员前置），测试用
`bootstrap_admin_test_pw_2026`；AEGIS_TEST_MYSQL_DSN 默认指向 RM2 隔离测试库（凭据为 FIXED TEST-ONLY，非生产）。

## 3. 与 §62 Slice A 验收点映射

1. 控制密钥与 Binding 密钥分离 → KeriKeyStateRef（控制摘要）+ GovernanceProjection/BindingKeySet（绑定面）
   分离，`TestSliceA1_ControlVsBindingKeySeparation`。
2. Binding 可独立替换 → GovernanceProjection Supersede + 重派生，`TestSliceA2_BindingIndependentReplacement`。
3. CapabilityEpoch 独立 → DomainCapabilityEpoch 与 DomainUseKeyEpoch 生命周期分离，`TestSliceA3`。
4. 撤销和信任变化真实影响授权 → 快照 Evaluate 撤销→DENY / 域冻结→FREEZE / 控制链断裂→DENY，
   `TestSliceA4`。
5. MySQL 状态来自链事件 → FoundationStore.Apply(ChainEvent) 投影模型 + up68 表带 chain_tx_hash，
   `TestSliceA5` + `TestUp68RealDB`。

## 4. 治理缺口 / 差异记录（fail-closed，不掩盖）

- **GAP-C1（治理记录缺失）**：workbreakdown plan §3 治理预批准表注明登记在
  `evidence/v29/governance-preapprovals.md`，但该文件在当前仓库不存在（全仓检索仅 workbreakdown plan
  一处引用）。任务卡 body 以 "预批准 A1（up68）/ 预批准 A3 KERI 策略" 引用了该记录。
  **处理**：依据任务卡 body 本身 + workbreakdown plan §3 预批准表的具体内容（up68 分配、KERI §5.8 状态引用
  策略）执行；本报告如实标记该记录文件缺失，建议 team-lead 补登记 `evidence/v29/governance-preapprovals.md`。
  不阻塞本卡（授权主体是任务卡 body）。
- **GAP-C2（人工复核提示）**：工作树含 V2.4 遗留的大量未提交变更（TASK-002 分类），
  本卡仅提交 packages/identityfoundation（新）+ apps/cloud-api-go migrations 两处受控增量，
  未触碰其余未提交变更（避免大杂烩提交）。审计者复核时须注意提交范围。
- **设计说明**：MySQL 层本轮实现为"链事件投影契约"（FoundationStore/ChainEvent + up68 投影表），
  真实 chain-event consumer 落库并入应用服务由后续 WP（WP5 密钥/权能治理 或独立接线）承接，
  本轮不改动已有业务服务，避免范围蔓延。这不改变 §53.3 语义——投影状态只由链事件派生。

## 5. 结论

**PASS**：WP1 公共身份底座按 V2.9.1 §62 Slice A + gap-matrix 能力行 1/6/7 交付，
5 个 Slice A 验收点全部有正式测试覆盖，up68 迁移真实 DB 跑通，evidence 七件套齐全。

## 6. 交付物清单
- 代码：packages/identityfoundation/*（types/kerikeystate/governance/epoch/capability/snapshot/store + 测试）
- 迁移：apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（up68）、migrations_identity_test.go（up68 测试）、up68_integration_test.go
- 证据：本目录七件套（environment/source/manifest/checksums/commands/stdout/stderr/final-report）
