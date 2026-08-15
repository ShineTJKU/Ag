# ADR-012 — KERI-Besu 双最终性控制平面（PROPOSED 基线，KB-00..KB-10）

状态: **PROPOSED**
日期: 2026-08-15
关联 CR: **CR-008**（docs/governance/change-requests/CR-008-aegisdrive-keri-besu-dual-finality.md，SUBMITTED）
关联审计: docs/audit/AUDIT_KERI_WITNESS_LEDGER.md（KB-00，DRAFTED）
分支/HEAD: feature/rm2-01b-keri-go @ 17264f885c343d0b73ab6f065db6cc3e189036d5

## 背景

当前系统存在两条平行可信链：KERI（→ KEL → control_states → Authorization）与
Besu（→ Evidence → Merkle → Settlement）。KB-00 基线重审计（AUDIT_KERI_WITNESS_LEDGER.md）
核实：

- Go KERI verifier 已生产运行，DurableKELStore（kel_* 表）为 KERI 唯一权威
  （apps/cloud-workers-go/internal/keri/durable.go:14-62）。
- control_states 为派生读模型；无生产授权门直接消费（授权门读
  gateway_identities.key_status，control_adapter.go:28-42）；「control_states=15 vs
  live KEL=2」计数 UNVERIFIED（仅未跟踪文档 AD-KB-ARCH-001:1085-1090 记录）。
- Besu QBFT（chainId 20261209）真实运行；Evidence→Merkle→Besu→Settlement 生产路径
  已接线（3 个 EvidenceBatchRegistered 上链）。
- 缺口：无分布式 KERI Witness 网络；KERI→KeyStateCheckpoint→Besu 仅 smoke/e2e
  工具级实现无生产调用者；identityfoundation FoundationStore 为内存 test double。

核心矛盾（AD-KB-ARCH-001 §2）：两条可信链在「控制状态生效」点不汇合，区块链可被
拿掉而不影响 `KERI → control_states → Authorization`。

## 决策

1. **采纳四文档设计为 PROPOSED 基线**：AD-KB-ARCH-001（架构）、AD-KB-SEC-001（安全
   规范）、AD-KB-PLAN-001（任务规划 KB-00..KB-10）、AD-KB-VVP-001（验收基线）作为
   KB-00..KB-10 的目标基线（docs/keri-besu/01..04）。该基线当前全部为 PROPOSED，
   未实现。
2. **KERI 密码学内核 MUST NOT 修改**：SAID 算法、canonical serialization、qb64、
   Ed25519、sequence/prior/next-commitment、pre-rotation、fork、recovery 语义保持
   不变；禁止 KERI SAID = keccak256（AD-KB-ARCH-001 §5；AD-KB-SEC-001 §4-5）。
3. **最终激活要求双条件**：关键控制状态激活必须同时满足
   `CRYPTO_VERIFIED`（KERI）与 `GOVERNANCE_FINALIZED`（Besu），即
   `CRYPTO_VERIFIED + GOVERNANCE_FINALIZED = ACTIVE_CONTROL_STATE`；任一不满足不得
   进入业务 ACTIVE（AD-KB-ARCH-001 §4；AD-KB-SEC-001 §1）。
4. **Witness 与 Registrar 严格分离**：禁止 Besu Validator = KERI Witness；OEM/
   Supplier/Operator 可同属一个机构但协议角色、密钥材料、进程、安全边界必须不同；
   四类密钥（controller/registrar/tx/validator）隔离（AD-KB-ARCH-001 §7-8；
   AD-KB-SEC-001 §3）。
5. **control_states 降级为带 provenance 的 derived cache**：不再作为 authority；
   增加 kel_sequence/kel_event_said/kel_event_said_ref/kel_head_digest/
   verification_bundle_digest/source_verifier_instance/projection_version 等
   provenance 字段（AD-KB-ARCH-001 §23-24；AD-KB-SEC-001 §29；AD-KB-PLAN-001
   KB-01 任务 2）。
6. **链离线永不产生新权威**：Besu 不可达时，新控制状态只能 PENDING_GOVERNANCE，
   不得 optimistic ACTIVE；已有 finalized 能力按 TTL policy 继续
   （AD-KB-ARCH-001 §33；AD-KB-SEC-001 §32；SP-09/SEC-07）。

本 ADR 仅冻结 PROPOSED 基线本身；CR-008 授权 + 各 KB 包独立 pre-audit gate PASS
前不产生任何实现。

## 理由

- 双最终性直接消除「区块链可拆卸」矛盾：KERI 管密码学有效性，Besu 管跨治理主体
  最终性，二者在控制状态激活点强制汇合（AD-KB-ARCH-001 §2/§4）。
- 不修改 KERI 内核：KERI 密码域与 Ethereum/Besu 密码域分离是安全底线，防止
  hash-domain 混淆（AD-KB-SEC-001 §5）；既有已验收 KERI Go 语义（ADR-011 冻结
  D-1..D-9）保持不回退。
- Witness/Registrar 分离 + 四类密钥隔离：避免单点信任与角色合谋
  （central verifier says PASS / validator=witness），支撑多机构治理拓扑
  （AD-KB-ARCH-001 §7-8；AD-KB-PLAN-001 KB-03/KB-09）。
- control_states 降级为 derived cache：其已被审计证实存在 orphan/seed 数据风险
  （G9-CUTOVER-GATE.md:14-19；F-6 UNVERIFIED 计数），继续作 authority 违反
  fail-closed 原则；provenance 化保证派生读模型可追溯（AD-KB-SEC-001 §29）。
- 链离线 fail-closed：满足 SP-09/SEC-07「chain outage creates no new authority」，
   与既有 fail-closed 姿态（UNSUPPORTED_* / PENDING 默认）一致。

## 后果

正面：
- 区块链成为车辆身份控制体系必要的安全组件（不可拆卸）。
- 关键控制状态激活具备跨治理主体最终性；Capability 通过 RootControlEpoch 绑定
  已最终化控制状态（AD-KB-ARCH-001 §20）。
- 形成 KERI→Besu→KERI 双向闭环（finality receipt → KERI ixn seal，§18）与
  Settlement→Remediation→KERI 演化闭环（§28-30）。
- 离线/链故障下不产生新权威，保持车辆安全边界（§33-34）。

负面：
- 大规模改造：KB-01..KB-10 依赖链长（00→01→…→10），实施窗口长、验收面广。
- 新增链上状态机与 Registrar 服务增加运维与密钥管理复杂度（多机构、多 failure
  domain）。
- control_states 降级可能影响现有读取方（投影折叠/API v2 读模型），需迁移兼容。
- PROPOSED 基线中的计数型论断（如 control_states=15）未经验证，KB-01 前需
  quiescent-DB 只读 SELECT 产出 dated 证据。
- 若 CR-008 未获授权，本 ADR 保持 PROPOSED，不驱动任何实现。
