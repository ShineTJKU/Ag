# AegisTrust V2.9.1 audit-WP1 安全审计报告（方案 B，重建版）

> 日期：2026-08-07 | 任务：t_41bcf52f（audit-WP1-2 WP1审计）| 角色：auditor
> 分支：main | 模式：只读 + 正式测试重跑（任务卡明示授权）
> 核对对象：WP1 产物 `evidence\v29\wp1\20260807-024211\`（t_e88940c6，已 done）
> 依据：SOP aegistrust-v29-remodel（§3 状态语义、§7 七件套、§8 禁止）；质量门禁 方案 B；任务卡 t_41bcf52f

---

## 0. 核对起点声明

- 加载技能 aegistrust-v29-remodel；上游依赖卡 t_e88940c6（WP1 公共身份底座）状态 done。
- 授权状态：本卡仅只读审计 + 任务卡明示"重跑正式测试命令核对真实性（非 Mock）"，故测试重跑获授权；
  未做任何实现性编码、未改代码、未启新容器（复用已有隔离测试 MySQL aegisdrive-rm2-mysql）。
- 权威范围来源：V2.9.1 §62 Slice A 验收点、workbreakdown plan §3 治理预批准表、WP1 final-report。
- 结论判定依据：测试真实性 + 5 个 Slice A 验收点函数体核对 + 对象存在性 + 迁移真实 DB + 证据七件套。

## 1. 边界核对（分支 / HEAD / 提交链 / 工作区）

- 分支：main；HEAD：c6b01d7（证据记录提交）。
- WP1 提交链（线性、父子连续）：
  - b780f26（前序治理提交）→ 61af50d（feat wp1，新增 packages/identityfoundation + up68）→ c6b01d7（chore，记录 WP1 证据七件套）。
  - 61af50d parent=b780f26，c6b01d7 parent=61af50d，链连续。
- WP1 提交范围干净：61af50d 仅改 packages/identityfoundation/* + apps/cloud-api-go migrations
  （migrations.go / migrations_identity_test.go / up68_integration_test.go），共 12 文件、+1857/-32。
  当前工作树对 WP1 相关路径无未提交变更（git status 空）。
- 工作树存在大量 V2.4 遗留未提交变更（TASK-002 分类），非 WP1 引入（与报告 GAP-C2 一致）。

## 2. 证据文档清单（WP1 七件套，evidence\v29\wp1\20260807-024211\）

| 文件 | 角色 | 审计结论 |
|---|---|---|
| environment.json | 环境快照 | head 字段存在溯源缺陷（见 GAP-1） |
| source.json | 权威来源引用 | 引用 workbreakdown plan / gate-approval / 权威文档，存在 |
| manifest.json | 清单/自描述 | 存在自引用 hash 过期（见 GAP-2），10 个内容文件 hash 一致 |
| checksums.sha256 | 校验和（11 条） | 10 条内容文件重算 OK；2 条自引用文件特殊（见 GAP-2） |
| commands/test-commands.txt | 正式命令原文 | 与重跑命令一致 |
| stdout/identityfoundation_test.txt | 单测输出 | 6/6 PASS，与重跑一致 |
| stdout/migrations_up68_unit.txt | up68 单测输出 | 2/2 PASS，与重跑一致 |
| stdout/migrations_up68_integration.txt | 真实 DB 输出 | 全链 up1→up68 PASS，与重跑一致 |
| stderr/empty.txt | stderr | 空 |
| final-report.md | 最终报告 | PASS；结论与证据一致，含如实 fail-closed 缺口 |
| artifacts/final-report.md | 报告副本 | 与 final-report.md 同 hash |

## 3. 逐项核对（每条附证据位置）

### 3.1 测试真实性（非 Mock）——任务卡第 1 项
独立重跑正式命令（go 1.24.13 / 隔离 MySQL 127.0.0.1:33308）：
- packages/identityfoundation `go build`=exit0、`go vet`=exit0、`go test -v -count=1 ./...`：**6/6 PASS**（0.736s）。
- apps/cloud-api-go migrations `-run TestUp68 -v -count=1`：**2/2 PASS**（0.773s）。
- 真实 DB `-tags=integration -run TestUp68RealDB -v -count=1`：**PASS（20.99s）**，全链 up1→up68 落库。
  测试真实执行（Timestamps 02:47 新时间戳，非缓存）；up68 实际应用到隔离 MySQL。
- stdout 记录输出与本次重跑逐字符一致（含 up1..up68 迁移序列），证明记录为真实运行快照，非伪造。

### 3.2 对象存在性——任务卡第 2 项
全部 6 个规范对象在 packages/identityfoundation/*.go 中真实定义（struct + 状态机）：
- KeriKeyStateRef（kerikeystate.go；PROPOSED→KERI_VERIFIED→FINALIZED，CONFLICTED/SUPERSEDED 不可控）
- GovernanceProjection（governance.go；AD-05 需引用唯一终局 KeriStateRef，FINALIZED 才可被 Binding 消费）
- RootControlEpoch / DomainGovernanceEpoch / DomainDependencyRef（epoch.go）
- DomainCapabilityEpoch / DomainUseKeyEpoch（capability.go；权限与用途密钥分离，激活 7 条件）
- EffectiveAuthoritySnapshot（snapshot.go；确定性 snapshot_hash + Verify()）
- FoundationStore / ChainEvent（store.go；§53.3 链事件投影契约）

### 3.3 边界/替换/撤销——任务卡第 2 项
- 控制/Binding 密钥分离：kerikeystate.go StateRefDigest（控制摘要）+ governance（Binding 面）分离；
  TestSliceA1 断言 capability id ≠ 控制 digest。**成立**。
- Binding 可独立替换：governance.go Supersede + UsableForBinding；TestSliceA2 验证 gp1 被 supersede 后不可用、
  gp2 可用（独立派生）。**成立**。
- 撤销影响授权：snapshot.go Evaluate fail-closed；TestSliceA4 验证 撤销(RevocationAffected)→DENY、
  域冻结→FREEZE、控制链断裂→DENY、确定性 + Verify() 重派生。**成立**（注意：撤销→DENY 经由显式
  RevocationAffected 输入标志，被撤销能力本身只令 CapabilityActive=false→FREEZE；见 INFO-2）。
- CapabilityEpoch 独立：capability.go cap.Activate/Revoke 与 uk.Activate 生命周期分离；TestSliceA3 成立。

### 3.4 MySQL 来自链事件——任务卡第 2 项
- dev 契约：store.go FoundationStore.Apply(ChainEvent)→投影（内存 test double），TestSliceA5 验证仅链事件
  可变更投影状态、撤销事件置 CapRevoked。**契约层成立**。
- schema：up68 DDL 建 foundation_chain_events + 7 张对象投影表，均含 chain_tx_hash（§53.3 投影来源语义）；
  TestUp68RealDB 断言 8 表 + 7 表 chain_tx_hash 列 + schema_migrations 记录 + 幂等重跑。**成立（真实 DB）**。
- 限制（如实记录）：尚无运行中 Go consumer 将链事件写入 MySQL 投影表；综合见 GAP-3。

### 3.5 测试名 ↔ 函数体 ↔ 证据输出 三方对照
逐一对齐，未发现复制粘贴式错配：
- TestSliceA1↔KeriKeyStateRef.StateRefDigest+NewGovernanceProjection；TestSliceA2↔Supersede/UsableForBinding；
- TestSliceA3↔cap.Activate/Revoke+uk.Activate；TestSliceA4↔snapshot.Evaluate/Verify；
- TestSliceA5↔memoryStore.Apply；TestInvariants_ADCoupling↔AD-05/06/07/09。
- 函数体与测试断言语义方向一致（fail-closed、确定性、状态机转换守卫）。

## 4. 迁移链记录完整性（up68）

- 迁移注册：migrations.go:86 `{Version: 68, Name: "create_identity_foundation_projection_tables", Up: up68}`；
  func up68 位于 migrations.go:3054，DDL 真实创建 8 表 + chain_tx_hash。
- 实际迁移序列（migrations.go + 集成 stdout）：1..59，64，65，66，67，68。即时序 59→64（无 60-63）。
- 真实 DB：up1→up68 全链应用 + 幂等重跑通过（20.99s）。up68 位于 up67 之后，与报告一致。
- 编号治理：workbreakdown plan §3 预批准 A1 允 up68+ 由 team-lead 分配登记；up68=68 未占用 60-63。
  但预批准登记文件缺失（见 GAP-4）。

## 5. 缺口列表

- GAP-1（MINOR）：environment.json 的 head 字段记录为 b780f26，而 WP1 代码
  （packages/identityfoundation/kerikeystate.go、up68）在 b780f26 不存在（git cat-file 于 b780f26 报存在磁盘但不在该提交，
  于 61af50d 正常）。现象：证据记录 HEAD 与代码提交不符；推断为测试时工作树含未提交的 WP1 代码、
  HEAD 仍为最后已提交 b780f26。影响：证据溯源 HEAD 不精确，但代码可复现（我已在 HEAD c6b01d7 重跑全部通过）。
  消除：后续证据 environment.json 应记录工作树状态或注明代码未提交。

- GAP-2（MINOR）：证据两处自引用校验文件存在循环不一致（内容未篡改）：
  - manifest.json 自描述条目为 sha256=7a2ecffc/bytes=2017，但磁盘/manifest.json 实际为 sha256=881bc66f/2942B。
  - checksums.sha256 自引用字段 f7093a83 是其自身早期版本 hash（经典循环，标准可接受）；
    但磁盘 checksums.sha256 实际 hash=35ff1af0。manifest 记录的 checksums.sha256 条目(35ff1af0)当前匹配磁盘。
  影响：仅 2 个自循环文件记录过期；**10 个内容文件（测试输出/报告/命令/环境/source）checksum 全部重算 OK**，
  且与 manifest 一致。不构成内容完整性失败。
  消除：重建 manifest（含自身最新 hash）+ 用不被自身循环污染的顺序重算；属记录卫生，非数据失实。

- GAP-3（MAJOR，范围如实披露）：Slice A 验收点 5"MySQL 来自链事件"仅交付到 契约+DDL 层；
  TestSliceA5 验证内存投影（非 MySQL），TestUp68RealDB 验证 MySQL DDL 建表 + chain_tx_hash。
  **不存在运行中 Go consumer 将链事件写入 MySQL 投影表**。报告 §4 已如实披露由后续 WP（WP5 密钥/权能治理或独立接线）承接。
  影响：作为运行系统的"MySQL 来自链事件"未达，属范围延后而非伪造。消除：WP5 必须实现
  chain-event→MySQL 投影 consumer 并补充真实 DB 端到端测试。

- GAP-4（MAJOR，治理登记缺失，报告已如实披露 GAP-C1）：workbreakdown plan §3 预批准表与 WP1 report 均引用
  `evidence/v29/governance-preapprovals.md` 作为 A1(迁移 up68)/A3(KERI §5.8 状态引用策略) 的登记处，
  但该文件在仓库内**不存在**（全仓检索 0 命中）。授权内容仍可见于 workbreakdown plan 表 + 任务卡 body，
  故授权链未失效，但指定的权威登记文件缺失。影响：治理可审计性降级；消除：team-lead 补建该登记文件。

- GAP-5（MINOR，报告文字准确性）：final-report §1.2 写"迁移链 1..59∪63..68；60-63 仍预留"，
  与实际代码不符——实际为 1..59∪64..68（60、61、62、63 全部未使用）。"1..59∪63..68" 与"60-63 预留"
  本身自相矛盾。影响：仅文字口径误导；功能上 1..59∪64..68 经真实 DB 验证成立。消除：修正报告迁移链标注。

## 6. 结论

**需人工复核（NOT FINAL PASS）**

理由：
1. WP1 核心交付**证据真实、可复现、非 Mock**：全部正式测试重跑 PASS（含真实 DB up1→up68、20.99s），
   6 个规范对象真实存在，5 个 Slice A 验收点函数体均有真实测试覆盖，checksums 10 个内容文件重算一致。
   **无伪造、无注水。**
2. 但存在 2 项 MAJOR 缺口（GAP-3：MySQL 运行时 consumer 未交付、延后 WP5；GAP-4：治理预批准登记文件
   缺失）及 3 项 MINOR（GAP-1 env head 溯源、GAP-2 自引用校验记录、GAP-5 迁移链标注）。
   依任务卡"BLOCKER/MAJOR → 下游不解锁"，GAP-3/GAP-4 属 MAJOR，需 team-lead / integrator 决议：
   - GAP-3 为报告已如实披露的范围延后，若 WP5 卡已明确承接该 wire 义务，则可在 WP5 前解锁本卡；
     否则需在解锁前登记该义务。
   - GAP-4 为治理登记缺失，需补证据文件后可视为关闭；不阻塞代码正确性。
3. 建议：team-lead 补 `evidence/v29/governance-preapprovals.md`（GAP-4）、在 WP5 任务卡登记
   chain→MySQL consumer 义务（GAP-3）、修正迁移链标注（GAP-5）。三项均可由人工决议后关闭；
   GAP-1/GAP-2 属记录卫生，随后续 evidence 规范修正。

未发现 BLOCKER；无伪造证据、无代码级功能性缺陷、无"声称≠实证"。

## 7. 审计不变性声明

- 本次审计全程**只读 + 仅正式测试重跑**：唯一落盘为本文档 `evidence\v29\audit\audit-report.md`（任务卡明示交付物）
  与空目录 `evidence\v29\audit\`；
- 未修改任何代码 / 文档 / 数据库 / 迁移；未对 evidence/v29/wp1 或 WP1 代码路径做任何写操作；
- 未执行任何 git 写操作（无 add/commit/push/checkout/reset 破坏性）；git status 对 WP1 相关路径为空；
- 未启动任何 Docker 容器（复用已在运行的隔离测试 MySQL aegisdrive-rm2-mysql，仅连接执行集成测试，属任务卡授权）；
- 测试执行均为正式命令（go build/vet/test，-count=1 干净重跑），未创建 hermes-verify-* 临时脚本；
- 现场命令：go build / go vet / go test / git cat-file / git log / git show / Get-FileHash /
  Select-String / Select-Object，除测试执行与证据落盘外全部只读。
