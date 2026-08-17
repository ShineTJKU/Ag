# 10 — CAPABILITY IDENTITY MATRIX（AREA J：能力 / 特性状态身份）

> CANONICAL-IDENTITY-CONFLICT-SURVEY / H-I-J-ROUTE-GOV-CAP · STRICT READ-ONLY 调查产物
> 调查时点: 2026-08-15T12:25:52 · 主仓库 HEAD: 67e8ef23eaaf677e0de11481db22a884f4d8d135 (feature/rm2-01b-keri-go)
> 身份定义: 能力 ID（capabilities.yaml 27 切片 / KB-* / gateway-v2 子能力）+ 各来源声明的状态。
> 规则: 只登记状态分歧；不指定 canonical；状态归属由 owner 治理决定。
> 独立工具复核: python tools/governance/validate_project_state.py 与 validate_capability_trace.py（只读，输出见下）。

## 0. 证据源（path @ ref : commit : sha256）

| # | 源 | 状态词汇 | commit | sha256 |
|---|----|----------|--------|--------|
| J1 | docs/project-management/capabilities.yaml | 能力状态（DISCOVERED/CLAIMED_IMPLEMENTED/…）+ summary 计数 | 67e8ef23 | 1f4513346b33d7fd92939913ded68f0e653dfaebafd19b55480e212b37b4c69a |
| J2 | docs/project-management/PROJECT.yaml | progress 计数 + active_branch/head_commit + gates | 67e8ef23 | ccb66ca0c8c97a55dfd39767ad1846a5202530262194b8a70efbdca3db348536 |
| J3 | docs/project-management/STATUS.md | 能力接受计数（0/27）+ 工作流状态 | 67e8ef23 | 7d7612463900fdb70497a16f01621341876142cd1835ea15250e39ceb89eb605 |
| J4 | docs/project-management/gateway-v2/STATUS.md | 子项目状态（G5_AAOS_ACCEPTED / *_VALIDATED / *_ACCEPTED） | 67e8ef23 | 108817025734f25fa8ce07662caa656e29e3e44876fa64fca6972ea24c805abd |
| J5 | docs/keri-besu/README.md | KB-00..10 状态（PASS 冻结/CONDITIONAL/PARTIAL/NOT ACCEPTED） | 67e8ef23 | 3d9f0316b7a6f12f46d97092d818939a87c0bbd8b8bd7b5db2ec010b24e51a8d |
| J6 | tasks/active/KB-01-AUTHORITY-BYPASS-REMEDIATION.md | "capabilities.yaml 27 个切片中无 KERI identity / control-state 切片" | 67e8ef23 | 37df72169ad82c2e6bb2c8e418bbdaeeac7854058f675e3787f095ae516f4f37 |
| J7 | tasks/active/RM2-06-CAPABILITY-SETTLEMENT.md | 能力切片 "capability/epoch、settlement/transition" | 67e8ef23 | 44915fafdb289d25d7d87f93e6a246a97cec40dd4121186df13282d395c6a6f2 |
| J8 | apps/cloud-api-go/internal/http/handlers/runtime.go | 运行时健康矩阵（9 服务 live probe） | 67e8ef23 | b94971aca26b68654d1af4debf66a9ea51e10e10bd32cfd953fa01fdf4b3e6ab |
| J9 | infra/docker/docker-compose.aegisdrive-final.yml | gateway-cpp 构建上下文=cockpit-runtime/gateway-cpp；gateway-v2（Go）profile-only | 67e8ef23 | b3a2a7ea29d962b3e6f96db892765d56a6e1871a2ecb8dab085c61ea4cb7482e |
| J10 | infra/docker/docker-compose.qbft-final.yml | gateway-cpp 构建上下文=apps/gateway-cpp | 67e8ef23 | 899cb0b1d6559d93ed1a21104adcf8ab9a8e0e96cc008ff94dc22af774bb23d2 |
| J11 | .gitignore | L55: cockpit-runtime/ 全目录 ignore | 67e8ef23 | 1052255f4537d0b2684f70b6017a0087e668de14184c2d65a5b2b139d99c6263 |
| J12 | apps/gateway-cpp/src（55 cpp, 56 tracked） vs cockpit-runtime/gateway-cpp/src（51 cpp, 0 tracked） | 双实现副本内容分叉 | 67e8ef23 / 未跟踪 | gateway_api_routes.cpp: apps=f187c51d…, cockpit=853b1e7e…（DIFFERENT） |
| J13 | tools/governance 验证器输出（运行于 67e8ef23） | validate_project_state: "summary.claimed_implemented 27 != actual 26"、"summary.discovered 0 != actual 1"、"G0 note declares CR-002 APPLIED but commit b2a4513 not found on branch"、20+ 任务卡 dir/status 不匹配；validate_capability_trace: PASS | 67e8ef23 | 工具本身只读 |

## 1. 冲突矩阵

| ID | 能力身份 | 冲突双方 | 分类 | 严重度 | Owner | refs（path@ref:commit:sha256 / FILE:LINE） | runtime_impact | required_decision |
|----|----------|----------|------|--------|-------|----------------------------------------------|----------------|-------------------|
| J-01 | capabilities.yaml 内部计数 | summary（27 CLAIMED_IMPLEMENTED / 0 DISCOVERED，J1 L297-304） vs 叶子（26 CLAIMED_IMPLEMENTED + 1 DISCOVERED=contract-governance，J1 L236） | STATUS_AUTHORITY_CONFLICT（自洽性） | MAJOR | 治理 owner（capabilities.yaml 唯一权威文件） | J1@67e8ef23:1f451334… L236,297-304; J13 验证器输出 | 权威文件内部计数矛盾；看板数字（铁律 10：进度按 capabilities.yaml）取哪个数？ | 决定 summary 计数按叶子重算（26/1）并修 note；不指定 canonical |
| J-02 | PROJECT.yaml 项目状态 | J2 progress（claimed_implemented 27 / discovered 0，与 J1 摘要同错） + active_branch=main + head_commit=d732fd7（2026-08-06） vs 实际分支 feature/rm2-01b-keri-go @ 67e8ef23 + G0 note 引用 commit b2a4513 不在分支上（J13 验证器确认） | REGISTRY_DRIFT / STATUS_CONFLICT | MAJOR | 治理 owner | J2@67e8ef23:ccb66ca0… L9-11,74-81; J13 验证器输出 | 机器可读项目状态指向不存在的 branch/commit；自动门禁读取会失效 | 决定 PROJECT.yaml 刷新机制（branch/HEAD/计数） |
| J-03 | Gateway V2 能力状态（FOUNDATION/OTA/DK/V2X/EVIDENCE/AAOS） | J3 STATUS.md: "0/27 ACCEPTED; all CLAIMED_IMPLEMENTED" vs J4 gateway-v2/STATUS.md: FOUNDATION_VALIDATED/ACCEPTED、OTA_ACCEPTED、DK_ACCEPTED、V2X_ACCEPTED、EVIDENCE_ACCEPTED、G5_AAOS_ACCEPTED vs 任务卡 TASK-013..019 ACCEPTED | STATUS_AUTHORITY_CONFLICT | HIGH | 收敛 Agent（能力状态）+ gateway-v2 子项目 owner | J3@67e8ef23:7d761246… L27; J4@67e8ef23:10881702… L8-11; tasks/authorized/TASK-013..019-*.md | 同一批能力在顶层状态（0/27）与子项目状态（ACCEPTED）矛盾；验收波次与看板数不一致 | 决定 gateway-v2 子项目状态与 capabilities.yaml 的对账规则（提升路径或隔离子项目状态） |
| J-04 | KERI 控制平面能力（KB-01..KB-10） | J5 docs/keri-besu/README.md 声明 KB-01..04 PASS 冻结、KB-05..08 CONDITIONAL、KB-09 PARTIAL/NOT ACCEPTED、KB-10 整改完成 PENDING vs capabilities.yaml 无任何 KERI/control-state 切片（J6 自述） | STATUS_AUTHORITY_CONFLICT（能力状态权威越出唯一权威文件） | HIGH | KB 线 owner + 治理 owner | J5@67e8ef23:3d9f0316… L46-58; J6@67e8ef23:37df7216… L15 | 能力树无法表示 KERI 线状态；验收映射（ACCEPTANCE_MAPPING）挂在 capabilities.yaml 之外 | 决定 KERI 能力切片是否纳入 capabilities.yaml（新建切片 vs 独立台账） |
| J-05 | gateway-cpp 实现副本 | J12 apps/gateway-cpp（56 个 tracked 文件，近期提交 146df134/b43bd62d/c965b46a） vs cockpit-runtime/gateway-cpp（51 cpp，0 tracked，J11 全目录 ignore，内容分叉：gateway_api_routes.cpp f187c51d vs 853b1e7e） + J9 compose aegisdrive-final.yml 从 cockpit-runtime/ 构建 + J10 qbft-final.yml 从 apps/ 构建 | RUNTIME_SOURCE_DRIFT | HIGH（若 aegisdrive-final.yml 为生产 compose，则生产镜像来自无版本溯源副本——边界 CRITICAL） | 部署 owner + gateway-cpp owner | J12@67e8ef23 + J11@67e8ef23:1052255f… L55; J9@67e8ef23:b3a2a7ea… L413-417; J10@67e8ef23:899cb0b1… L243-246 | 同一逻辑能力（gateway-runtime）两份分叉源码；生产镜像内容取决于选用哪个 compose 文件 → 跨部署行为不一致 | 决定唯一构建源（apps/gateway-cpp 或 cockpit-runtime/gateway-cpp）并解除 .gitignore 引用；不指定 canonical |
| J-06 | capabilities.yaml implementation_paths 溯源 | J1 多处 implementation_paths 指向 cockpit-runtime/gateway-cpp/… 与 cockpit-runtime/qt-cockpit/…（J11 全部未跟踪） vs validate_capability_trace PASS（只查磁盘存在） | ORPHAN_CANONICAL_REFERENCE / UNKNOWN_PROVENANCE | HIGH | 治理 owner（能力溯源）+ 实现 owner | J1@67e8ef23:1f451334… L28,37,49,79,88,100,121,130,139,220; J11@67e8ef23:1052255f… L55 | 唯一权威能力文件引用的实现路径无 git 溯源（0 tracked 文件）；验收重放无法从受控提交重建 | 决定能力溯源路径改为 tracked 路径（apps/gateway-cpp、apps/qt-cockpit）并补证据 |
| J-07 | 能力切片 ID "capability/epoch、settlement/transition" | J7 RM2-06 任务卡能力切片字段引用 vs capabilities.yaml 27 切片中不存在 | ORPHAN_CANONICAL_REFERENCE | MAJOR | 收敛 Agent | J7@67e8ef23:44915faf… L16; J1@67e8ef23:1f451334…（27 切片清单） | 任务声称的能力切片在权威能力树无 ID；验收映射断裂 | 决定 capability/epoch、settlement/transition 是否入能力树 |
| J-08 | contract-governance 能力 | J1 状态=DISCOVERED（L236） vs 同条目 note 描述 RM2-DEPLOY15 15/15 合约已部署、receipt+getCode+role+smoke 全 PASS、DEPLOYED 成熟度 | STATUS note 内部张力 | MINOR | 收敛 Agent | J1@67e8ef23:1f451334… L236-244 | 状态 DISCOVERED 与 note 的部署完成描述张力（note 自解释部署≠接受，但状态仍停在 DISCOVERED） | 决定 contract-governance 状态是否按部署证据提升（走 IMPLEMENTED_VERIFIED） |
| J-09 | 运行时健康矩阵 ↔ 能力状态 | J8 runtime.go 9 服务 live probe（Cloud/MySQL/MinIO/Besu/Gateway/Simulator/SignalHub/Twin/Console） vs J1 能力状态无映射关系；Gateway 探测目标=gateway-cpp:8200（J8 L90）与 J5/J9 gateway-v2(Go) 无探测关系 | REGISTRY_DRIFT（探测面 vs 能力树缺映射） | MINOR | 部署 owner + 治理 owner | J8@67e8ef23:b94971ac… L89-105; J1@67e8ef23:1f451334… | 健康矩阵与能力状态两套语义互不映射；Gateway 双实现只有 C++ 被探测 | 决定健康矩阵与能力树映射或明确为两轴 |
| J-10 | gateway-runtime 能力双实现（C++ vs Go） | J9 compose aegisdrive-final.yml gateway-v2（Go, profile-only） + gateway-cpp（C++, 默认） vs S7 aegistrust-gateway-go 路由面 vs S6 C++ 路由面（见 08 矩阵 H-12/H-13） | MULTI_CANONICAL（运行态身份） | HIGH | 部署 owner + Gateway owner | J9@67e8ef23:b3a2a7ea… L379-413; apps/aegistrust-gateway-go/internal/service/service.go@67e8ef23:eb9fe5f2…; apps/gateway-cpp/src/gateway_api_routes.cpp@67e8ef23:f187c51d… | 同一能力两个 runtime 并存（profile 控制），路由面/鉴权面不同；TASK-027/AAOS 消费 Go 面，运行时矩阵探测 C++ 面 | 决定 gateway 运行态唯一性/切换治理（CR-004 线） |

## 2. 特殊问题说明

- 能力状态词汇（operating-policies.md §3.1）：DISCOVERED / CLAIMED_IMPLEMENTED / IMPLEMENTED_VERIFIED / VALIDATED / ACCEPTED / REJECTED / SUPERSEDED / BLOCKED——本矩阵只按此词汇登记冲突。
- 同 capability 一处 ACTIVE 一处 PLANNED 的直接实例：J-03（顶层 0/27 vs 子项目 ACCEPTED）、J-04（能力树无 vs KB 台账 PASS/PARTIAL）即为 STATUS_AUTHORITY_CONFLICT 实例。
- 跨分支能力状态（KB 线）与 Area I（I-13/I-14）联动：KB 状态权威在 docs/keri-besu/README.md（未跟踪于 capabilities.yaml），且 KB-02..04 卡只在分支空间。

## 3. 计数汇总（AREA J）

- 冲突登记数: 10（J-01..J-10）
- CRITICAL: 0（注: J-05 若 docker-compose.aegisdrive-final.yml 为生产 compose，生产网关镜像将来自无 git 溯源的 cockpit-runtime/ 副本，应视为 CRITICAL 边界）
- HIGH: 5（J-03, J-04, J-05, J-06, J-10）
- MAJOR: 3（J-01, J-02, J-07）
- MINOR: 2（J-08, J-09）
- 阻塞: J-05（生产构建源无溯源）为最高优先治理项；J-01/J-02 影响自动门禁读数
- 需要 governance decision 的 owner: 治理 owner（J-01,02,06）、收敛 Agent（J-03,07,08）、KB 线 owner（J-04）、部署/Gateway owner（J-05,09,10）
