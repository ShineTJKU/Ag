# 17_CANONICAL_OWNER_MATRIX

> Survey: CANONICAL-IDENTITY-CONFLICT-SURVEY / X-CROSS-CUTTING (17)
> Date: 2026-08-15T12:25:52 | Mode: STRICT READ-ONLY
> 对每个冲突对象回答“谁有权决定 canonical”。OWNER 只能来自已有事实（BACKEND / KERI_WORKLINE / EVIDENCE / OTA / V2X / PLATFORM / DEPLOYMENT / SECURITY_GOVERNANCE / UNKNOWN）；无法证明 → UNKNOWN_OWNER，不得擅定。

## 1. 矩阵

| # | 冲突对象 | 冲突内容（摘要） | 已证事实（owner 依据） | OWNER | 需做的 governance decision | 阻塞? |
|---|---|---|---|---|---|---|
| O-01 | 迁移 version 98-104 命名空间（GC01 gc0x/tgr_ 线 vs main/kb 线） | 同一整数 version id 两线语义不同 | 无任何文件显式声明 GC01 线对 version id 的所有权；仅分支名 rm2-gc-01-r0 + 迁移名 gc0x + docs/governance/policies/RM2_GOVERNANCE_CLOSURE_POLICY.md 可推断属于 RM2 governance-closure 工作线，但**无 in-repo ownership 声明**；GC01 分支本身未 merge 到 main | UNKNOWN_OWNER（疑似 PLATFORM/治理收拢线，无法证明） | 裁定 version 98-104 的 canonical 归属（main/kb 线 vs GC01 线），并决定 GC01 是否必须重编号（如 200+）或永不并入共享 DB | YES（合并/部署任何一线前） |
| O-02 | 迁移 103-108（KERI 线） | 仅 kb 线存在，main 缺 | up109.go @ 7cba8c91 注释显式声明 “Ids 103-108 are RESERVED for the external KERI workline (kb branches: control_state_provenance .. control_remediation_requirements)”；kb01..kb10 全为 KERI 工作线产出 | KERI_WORKLINE | 授权把 103-108 注册表并入 main 收敛分支；确认与 GC01 v98-104 无冲突 | YES（main 要复现 live schema 前） |
| O-03 | 迁移 109（revoked_tokens） | 仅 BUGFIX 线存在，main 缺 | up109.go @ 7cba8c91 注释显式声明 “migration id 109 is owned by BACKEND-BUGFIX-WAVE-A / A06” | BACKEND | 授权 109 并入 main 收敛分支（与 KERI 线 103-108 顺序/编号已协调） | YES（main 要复现 live schema 前） |
| O-04 | packages/canonical 错误码注册表 vs internal/protocol 错误码（28 条） | canonical 12 条（frozen, 0 runtime 调用者） vs app 内 28 条（runtime 实际使用） | packages/canonical 为 KERI/RM2 线引入（keriwire/trustevent/operationstate）；internal/protocol/errors.go 自述镜像 aegisdrive_protocol_contract_v1.md §12（协议契约，AGENTS.md 权威源 #5）；双方均自述 canonical | 错误码语义归属 BACKEND（协议契约 §12 属 app 协议层）；“frozen 注册表” 裁定权在 SECURITY_GOVERNANCE（错误码涉及安全语义：NONCE_REPLAY vs NONCE_REPLAY_DETECTED、CHAIN_UNAVAILABLE vs CHAIN_QUORUM_LOST） | 裁定单一错误码权威（保留 canonical 12 条并让 runtime 接入，或废弃 canonical 注册表并以 internal/protocol 为契约真值）；修复 registry/error-codes.csv 孤儿 | YES（跨服务错误契约统一前） |
| O-05 | 操作状态机（operationstate vs e2e_opid.go vs 前端） | canonical operationstate 已用，但 OTA 链与前端保留硬编码副本 | operationstate.go 注释：PRE-CPDL TASK-05，frozen 2026-08-15，由 RM2/KERI 线产出并被 BACKEND 服务消费；OTA e2e_opid.go 属 OTA 工作线 | 状态机语义 = KERI_WORKLINE/RM2（产出方）；消费方 BACKEND+OTA；裁定（消除 shadow 副本）需 BACKEND（ops 服务）与 OTA 工作线协调 | 授权删除/改造 OTA e2e_opid.go 与前端硬编码副本，统一走 operationstate | NO（不阻塞运行，漂移风险） |
| O-06 | 协议原语双权威（internal/protocol JCS vs packages/canonical CBOR） | 证据路径用 internal/protocol，权威路径用 canonical | internal/protocol 属 app 层协议契约实现（BACKEND）；packages/canonical 属 KERI/RM2 线 | 各域 OWNER 已明确（BACKEND 管协议契约实现；KERI_WORKLINE 管 canonical）；**跨域裁定**（哪些原语归谁）需 PLATFORM（架构治理） | 定义 canonical JSON/CBOR 使用边界，避免哈希/签名输入分叉 | NO（当前各自域内一致） |
| O-07 | merkle/evidence_hash 双实现（api 版 vs workers 版 vs evidencev29） | api 2ce3edfbf796 ≠ workers c915007ea5af；evidencev29 第三实现 | evidence 相关实现属 EVIDENCE 工作线；被 BACKEND apps 消费 | EVIDENCE | 裁定证据哈希/merkle 单一实现（evidencev29 或 internal/protocol），跨节点哈希一致性 | YES（若两 worker 对同一事件产生不同 merkle root，链上/审计会分叉） |
| O-08 | contract_addresses.besu.json 四变体（main/kb10/GC01/RM2-12C） | 同一逻辑清单 4 套地址 | configs/chain + deploy/contracts/deployment-manifest.json 属 DEPLOYMENT 产物；2026-08-14 部署决策为“用户冻结”（RM2-DEPLOY15 证据），链属 PLATFORM（besu-qbft） | DEPLOYMENT（地址真值）+ PLATFORM（链实例） | 裁定当前 canonical 链实例与合约地址集；对 live（2026-08-15 新链，无合约）执行新部署并更新清单，或恢复旧链 | YES（链状态悬空，fail-closed 启动校验会失败） |
| O-09 | live 链 genesis/合约与 manifest 不符（2026-08-15 重建链） | 记录 genesis d39b74dc vs live c4c2fff1；15 合约链上无 code | 链重建属 DEPLOYMENT/环境管理；若重建影响 finality/锚定语义 → SECURITY_GOVERNANCE（链状态真值/hash/finality） | DEPLOYMENT（主）；SECURITY_GOVERNANCE（finality/锚定影响评估） | 判定链重建是否有意、是否需安全审计；决定恢复旧链还是新链重新部署 | YES（CRITICAL） |
| O-10 | capabilities.yaml 路径漂移（cockpit-runtime/）与状态分叉（main vs RM2-12C） | implementation_paths 指向不存在目录；RM2-12C 降级 contract-governance 状态 | capabilities.yaml 为 CR-002 治理框架产物（docs/project-management），归属治理/规划线 | PLATFORM（能力状态真值） | 授权修正路径并统一两线能力状态 | NO |
| O-11 | api_interface_registry.md 过期 | 2026-06-27 后未更新；全分支同内容 | 注册表为治理产物（AGENTS.md 权威源 #5），维护方为规划/治理线 | PLATFORM | 授权重跑路由清单并更新注册表 | NO |
| O-12 | ADR-010 / CR-003 注册无物理文件 | 治理注册表引用不存在文件 | 已由 CR-008 GAP-4 / AUDIT_KERI_WITNESS_LEDGER GAP-4 记录为已知缺口；ADRs 由治理框架（CR-002）管理 | PLATFORM（治理注册表） | 补写物理文档或从注册表移除 | NO |
| O-13 | router.go 路由/鉴权语义（main vs BUGFIX） | BUGFIX 增加 user:manage 权限中间件、移除无调用者路由 | router 属 cloud-api-go（BACKEND）；BUGFIX-WAVE-A 为 BACKEND 修复线 | BACKEND | 授权把 BUGFIX 路由鉴权语义合入 main（若 RBAC 加固为预期生产行为） | YES（鉴权语义分叉，生产可能缺少鉴权） |
| O-14 | vendor 快照陈旧（cloud-workers-go/vendor/aegisdrive/*） | vendor 副本缺 operationstate/keriwire；构建走 replace | vendor 管理属 BACKEND（worker 构建链） | BACKEND | 决定删除 vendor 残留或补全；确保 -mod=vendor 构建与 packages 一致 | NO（当前 replace 生效，构建正确） |

## 2. UNKNOWN_OWNER 计数

UNKNOWN_OWNER_COUNT: 1（O-01 GC01 迁移 version 98-104 命名空间 —— 无 in-repo ownership 声明；其余对象均有可证明的事实 owner）。

## 3. 需要 owner 决策的阻塞项（汇总）

- **CRITICAL/阻塞**: O-01（version 98-104 命名空间冲突，UNKNOWN_OWNER）、O-08/O-09（链真值悬空: genesis 不符 + 合约缺失，DEPLOYMENT+SECURITY_GOVERNANCE）、O-02/O-03（main 合并 103-109 注册表，KERI_WORKLINE+BACKEND）、O-07（merkle 单一实现，EVIDENCE）、O-13（路由鉴权语义，BACKEND）
- **非阻塞**: O-04/O-05/O-06/O-10/O-11/O-12/O-14（治理/文档/副本清理，owner 已明确）