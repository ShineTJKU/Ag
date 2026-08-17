# RM3 — BINDING MATRIX REMEDIATION 主计划（Owner 已拍板，按矩阵执行）

```text
STATUS          = ACTIVE（Owner 2026-08-15 指令"开始修复"）
AUTHORITY       = AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 — BINDING（commit 6a991bfa）
BASE_COMMIT     = 6a991bfa
IMPLEMENTATION_STATE 规则：逐对象如实推进，禁止冒充 VALIDATED/ACCEPTED（铁律 #7 + §1）
```

## 0. 执行原则

1. 每波次 = 任务包（tasks/authorized/，按 TASK-template），base_commit = 6a991bfa。
2. 只改矩阵冻结规则要求的内容；规则本身冻结，任何偏离 = CR/ADR（矩阵 §5）。
3. 每个任务包完成 = 代码 + 测试 + 验收命令 PASS + 证据归档（evidence/current/<TASK-ID>/）+ 单意图提交。
4. 提交序列遵循 boundary-contract §四：feat/fix → evidence → chore。
5. IMPLEMENTATION_STATE 迁移：NOT_REMEDIATED → REMEDIATED_CANDIDATE_NOT_INTEGRATED（Wave-A 候选合入时）→
   INTEGRATED_NOT_VALIDATED → VALIDATED（dated 证据）→ ACCEPTED（独立审计）。

## 1. 波次与任务包（owner 固定优先级）

### WAVE 0 — P0-A 治理底座（前置已完成/进行中）
| 任务 | 主题 | 矩阵依据 | 状态 |
|---|---|---|---|
| （已完成） | CR/ADR 受控 | CARD-09 | fdf9dc3a |
| （已完成） | migration 证据仲裁 | CARD-07 | 10B + 10 号矩阵 |
| RM3-P0A-1 | migration 中央 registry 建立（version/owner/commit/checksum） | CARD-07 §4 | PENDING（与 Wave1 并行，先 registry 文档+校验工具） |

### WAVE 1 — P0-B 安全真值（先行）
| 任务 | 主题 | 矩阵依据 | IMPLEMENTATION_STATE 目标 |
|---|---|---|---|
| **RM3-01** | Evidence anchor fail-closed：合约代码守卫 + 零地址修复 + handler 直写移除 + 前最终性语义 | CARD-01；§3.6 anchor | NOT_REMEDIATED → INTEGRATED_NOT_VALIDATED |
| RM3-02 | Evidence 单一写口 EvidenceWriter.PostEvent（全局序列/事务链头/幂等/STRICT reject）+ evidencesvc up45 已删列修复 | CARD-02；§3.6 | NOT_REMEDIATED → INTEGRATED_NOT_VALIDATED |
| RM3-03 | 假真值清除：chain_confirmed/chain_connected/peer-N/deployed_at/now+30d → UNKNOWN/DERIVED 语义 | CARD-06/12；§3.8 | NOT_REMEDIATED → INTEGRATED_NOT_VALIDATED |
| RM3-04 | control_states 投影：DERIVED 标注 + 读取校验 + 残留清理；EffectiveAuthority 独立 | CARD-05/18；§3.2 | NOT_REMEDIATED → INTEGRATED_NOT_VALIDATED |

### WAVE 2 — P0-C 状态所有权
| 任务 | 主题 | 矩阵依据 |
|---|---|---|
| RM3-05 | Vehicle 三态分离（RegistrationState/BindingState/Availability）+ receipt 驱动 binding + DDL default 移除 | CARD-03；§3.1 |
| RM3-06 | OTA Campaign 单一状态机 + Authorization 正交 + key-grant 前置修正 | CARD-04；§3.4 |
| RM3-07 | DK 真值：删硬编码 chain_confirmed、RowsAffected 校验、列对齐、evidence 真值不复制 | CARD-12；§3.3 |

### WAVE 3 — P1 所有权与语义
| 任务 | 主题 | 矩阵依据 |
|---|---|---|
| RM3-08 | T6 失败语义：APPLIED/PENDING/BLOCKED/FAILED + ATOMIC/DURABLE/BEST_EFFORT + RowsAffected==0 不得成功 | CARD-15；§3.7 |
| RM3-09 | RBAC 敏感读 deny-by-default（user:manage/fleet:read/governance:read/audit:read）+ Wave-A 候选合入 | CARD-10；§3.7 |
| RM3-10 | OTA mutation 鉴权（ota:manage）+ execute-sim 下生产路由 | CARD-11；§3.8 |
| RM3-11 | trust_events 单写者 TrustEventWriter.Post + trust_event(up57) DEPRECATION | CARD-13；§3.5 |
| RM3-12 | packages/protocol 单源 + 双 states.go 收敛（ADR PIA-01） | CARD-19；§3.8 |
| RM3-13 | execution 三维（Mode/Outcome/Evidence）+ 禁报 EVIDENCED 无证据 | CARD-17；§3.8 |
| RM3-14 | settlement 词汇收口 + 部署就绪（BLOCKS_GOVERNANCE=NO / BLOCKS_RELEASE=YES） | CARD-08；§3.7 |
| RM3-15 | keri_control_outbox 边界（UPSTREAM_PRIVATE）+ 消费面 | CARD-14；§3.2 |
| RM3-16 | API registry 自动派生（router→OpenAPI→registry→前端校验） | CARD-16；§3.8 |

### WAVE 4 — P2 收尾
| 任务 | 主题 | 矩阵依据 |
|---|---|---|
| RM3-17 | 能力验收推进（capabilities.yaml 逐切片按波次提升） | §3 ACCEPTANCE_LEVEL |
| RM3-18 | 剩余低危碰撞清理（04/05 号矩阵 V/T 登记） | CARD-03 关联 |

## 2. 每个任务的产出约定

- 任务包：tasks/authorized/TASK-RM3-XX-<名称>.md（五维状态、允许/禁止修改、验收命令、证据要求）。
- 实现：按允许路径；测试随代码；禁止 mock 掩盖（铁律）。
- 证据：evidence/current/TASK-RM3-XX/<时间戳>/（命令、输出、退出码、manifest.sha256、changed-paths）。
- 提交：`fix(rm3-XX): <主题>` / `feat(rm3-XX): <主题>`；一个提交一个意图。

## 3. 开始条件

Owner 已指示"开始修复"；RM3-01 已获授权（本计划 = 授权依据，任务包内 decision_status=RATIFIED）。
