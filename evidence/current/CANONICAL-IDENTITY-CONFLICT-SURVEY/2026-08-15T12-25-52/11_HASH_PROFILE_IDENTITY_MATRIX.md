# CANONICAL-IDENTITY CONFLICT SURVEY — 11_HASH_PROFILE_IDENTITY_MATRIX (AREA K)

**Survey:** CANONICAL-IDENTITY-CONFLICT-SURVEY / B-C-PROTOCOL-ERROR-HASH
**Timestamp:** 2026-08-15T12:25:52
**Mode:** STRICT READ-ONLY — 只调查，不修复，不选 canonical
**Reference commits:** main HEAD = 67e8ef23eaaf677e0de11481db22a884f4d8d135；kb10 = df85ffe3
**Scope scanned:** payload_hash / event_hash / prev_hash / Merkle root / snapshot digest / profile-version 标识 的 ALGORITHM / PREIMAGE / ENCODING / DOMAIN_SEPARATOR / VERSION / SOURCE / CALLERS
**Special question Q10:** 有。协议/哈希层面存在 canonical source 与生产 shadow copy 并存（见 K-01c、K-03、K-04）。

---

## 1. Hash Profile 清单

### K-01 event_hash：同一逻辑名，三套互不兼容公式（CRITICAL）

| 维度 | ① protocol.EventHash（云协议 §8.1） | ② evidencev29.EvidenceRecord.EventHash（RM2 §43.1） | ③ aegistrust-gateway-go evidence.hashEvent（车端 journal） |
|---|---|---|---|
| LOGICAL_NAME | event_hash | event_hash | event_hash |
| ALGORITHM | SHA-256 | SHA-256 | SHA-256 |
| PREIMAGE | protocol_version|vehicle_id|gateway_id|event_type|sequence_number|prev_event_hash|payload_hash（7 段，'\|' 连接） | "AEGIS:EVIDENCE:v2" || 固定有序字段字节（EvidenceID..SecureTime 19 段，无分隔符、长度前缀方式，u64 大端） | "AEGIS:EVIDENCE:v1\x00" || json.Marshal({ID,Op,Domain,Kind,Payload,Prev,At})（Go 结构体字段序 JSON） |
| ENCODING | 字符串拼接（ASCII） | 原始字节定序（平台无关） | 非 canonical JSON（Go struct 字段序，非 JCS 键排序） |
| DOMAIN_SEPARATOR | 无（仅版本常量在段内） | "AEGIS:EVIDENCE:v2" 前缀 | "AEGIS:EVIDENCE:v1\x00" 前缀 |
| VERSION | AEGIS-EVIDENCE-V1（常量，见 canonical_json.go:30） | AEGIS:EVIDENCE:v2（域串内） | AEGIS:EVIDENCE:v1（域串内） |
| PREV_HASH 哨兵 | "-" | zeroHex（"0x"+64 个 0） | "0x0" |
| SOURCE | apps/cloud-api-go/internal/protocol/evidence_hash.go:44-61 (D8A6FAE2...)；workers 同；gateway-cpp protocol_contract.cpp:204-219 (BA61EBFD...) | packages/evidencev29/evidence_record.go:56-77 (7E705888...) | apps/aegistrust-gateway-go/internal/evidence/evidence.go:76-84 (900B29BF...) |
| CALLERS | cloud-api evidence 服务 / workers 锚定 worker / gateway-cpp | cloud-workers（go.mod 依赖 evidencev29）、RM2 证据记录 | aegistrust-gateway-go 车端 Chain.Append / VerifyChain |
| CONFLICT | SAME_ID_DIFFERENT_CONTENT：三者互算不出相同摘要；同名字段在不同链路不可互验；"AEGIS-EVIDENCE-V1" 与域串 "AEGIS:EVIDENCE:v1"/"v2" 版本标识并存且 v1/v2 指代不同 preimage |
| SEVERITY | **CRITICAL**（证据哈希真值分叉：云协议链、RM2 记录链、车端 journal 链各自 self-consistent 但跨系统无法对账；任何跨层校验若按同名哈希比较必失败） |
| OWNER | 平台协议 owner + evidencev29 owner + 车端软件 owner（governance 决定唯一 event_hash 定义与版本映射） |

### K-02 payload_hash：跨实现一致，但链路语义不统一

| 维度 | 值 |
|---|---|
| 定义 | protocol.PayloadHash = sha256_hex(CanonicalJSON(payload))（evidence_hash.go:19-31）；C++ PayloadHash = sha256_hex(CanonicalJSON(payload))（protocol_contract.cpp:199-202）→ 公式一致（IDENTICAL_COPY） |
| 歧义 | 车端 hashEvent 的 PayloadHash 由调用方传入（opaque），未规定 canonical JSON 前提；evidencev29 的 PayloadHash 亦为输入字段。→ payload 的 canonicalization 契约只在云协议层强制，车端/RM2 依赖调用方自律 |
| CLASSIFICATION | SEMANTICALLY_EQUIVALENT（云层）/ UNKNOWN_PROVENANCE（车端输入） |
| SEVERITY | MAJOR |
| OWNER | 协议 owner（明确 payload canonicalization 的端到端强制点） |

### K-03 Merkle root profile：Go 与 C++ 主实现一致，但 C++ 保留已删除的 legacy BatchRoot（HIGH）

| 维度 | Go（protocol/merkle.go） | C++（protocol_contract.cpp） |
|---|---|---|
| leaf | sha256(0x00 || event_hash_bytes)，strict hex | 同（MerkleLeafHash:283-296） |
| inner | sha256(0x01 || left || right)，duplicate-last，seq 升序 | 同（MerkleParentHash:300-311） |
| 空 batch | error | ok=false |
| IsLegacyBatch | merkleRoot == ""（batch_root 概念已删，merkle.go:155-159） | merkle_root.empty() || merkle_root == batch_root（protocol_contract.cpp:430-432）——**C++ 仍接受 legacy 拼接根** |
| BatchRoot（concat-hash） | 已删除（注释"legacy BatchRoot 已彻底删除"，merkle.go:7-12；migrations up45 DROP COLUMN batch_root；evidence_integrity_contract.md:6,34 声明"batch_root 已完全删除"） | **仍存在**（protocol_contract.cpp:222-236 batch_root=sha256(join(sorted event_hash,'\|'))），VerifyBatch/IsLegacyBatch 仍引用 |
| CONFLICT | SAME_ID_DIFFERENT_CONTENT（文档与 Go 声称 batch_root 全删，C++ 保留并作为接受路径）；SHADOW_AUTHORITY（C++ 可能以 legacy 根通过校验，Go/DB 拒绝） |
| SEVERITY | HIGH（hash/finality 语义跨语言不一致；C++ 端存在旧数据兼容路径但 DB 列已删，behavior 分叉） |
| EVIDENCE | merkle.go 4A71993D...；protocol_contract.cpp BA61EBFD...:222-236,430-432；evidence_integrity_contract.md 4FAF6539...:6,34 |
| OWNER | gateway-cpp owner + 平台协议 owner |

### K-04 schema_id 推导：canonical 与 v2xlight 双实现

| 维度 | 值 |
|---|---|
| 公式 | schema_id = SHA256( profile || '\x00' || object_type || '\x00' || be32(version) )，profile="AEGIS-DETERMINISTIC-CBOR-V1" |
| 实现 A | packages/canonical/schema.go:75-87 SchemaIDDerivation（06517F76...） |
| 实现 B | packages/v2xlight/types.go:39-57 SchemaID（9C9E05F9...），常量 SchemaProfile 重复声明（:34） |
| 当前一致 | 字符串与公式一致（可互算） |
| 风险 | 双副本无 import 约束；任一侧改动 profile 字符串或推导即静默分叉 → RUNTIME_SOURCE_DRIFT |
| SEVERITY | MAJOR（schema 身份分叉将直接改变所有 envelope 摘要，属于 CRITICAL 的诱发条件） |
| OWNER | governance/registry owner |

### K-05 指纹 profile（SHA256_SPKI_DER / SHA256_AEGIS_ECDH_P256_SEC1）

| 维度 | 值 |
|---|---|
| 定义 | Go protocol/fingerprint.go:22-31（A2353337...）；C++ protocol_contract.hpp:42-47（C0091A44...）；gateway_identity_manager.cpp:334,395 用 FingerprintFromAegisString |
| 公式 | legacy = sha256("AEGIS-ECDH-P256:"+base64(0x04||X||Y))；standard = sha256(SPKI_DER) |
| 比对 | 一致（IDENTICAL_COPY）；parity 测试 protocol_test.go:94-153 |
| 注意 | docs/architecture/aegisdrive_protocol_contract_v1.md:22 记录历史 bug：gateway_identity_manager.cpp:366 曾对整个私钥 JSON 文件体做哈希——现代码已改（:334/:395 走协议库），但 project-history 未归档根因→ UNKNOWN_PROVENANCE 的历史残留描述 |
| SEVERITY | MINOR（当前一致）/ MAJOR（双 profile 并存、legacy vs standard 转换期未结） |
| OWNER | 平台协议 owner |

### K-06 其他 hash profile（单点/一致）

| LOGICAL_NAME | 定义 | 结论 |
|---|---|---|
| AEGIS-OFFLINE-DK-LEASE binding digest | cloud-api digitalkeyoffline/receipt.go:116；gateway-cpp offline_dk_verifier.cpp:153 | IDENTICAL_COPY（parity 测试） |
| AEGIS-GATEWAY-RECEIPT canonical | receipt.go:116；offline_dk_receipt.cpp:21 | IDENTICAL_COPY |
| kel_event_said_ref = keccak256(bytes(said_qb64)) | 仅 kb10 分支：migrations up103.go / cloud-workers controlstate/provenance.go（git grep feature/kb10-full-security-e2e）；main HEAD 无 | UNKNOWN_PROVENANCE（主分支无此 profile；EVM 域引用仅存在于 KERI 线，回归 main 前身份未登记） |
| CompatDigest（ECU target binding） | apps/cloud-api-go/internal/authorityruntime/ecu_target_binding_gate.go:79-85 | 单点 sha256 profile，测试断言确定性（ecu_target_binding_gate_test.go:12-34） |
| 状态 digest（stateDigest 32B） | Besu checkpoint_registry.go:17（RM2-D2 §12 锚定摘要，非全 KEL） | 单点，与 event_hash 无命名冲突 |

---

## 2. 汇总

| ID | identity_type | logical_id | classification | severity | 需要治理决策 |
|---|---|---|---|---|---|
| K-01 | event_hash | event_hash（3 公式） | SAME_ID_DIFFERENT_CONTENT / SHADOW_AUTHORITY | CRITICAL | 唯一 event_hash 定义+版本映射 |
| K-02 | payload_hash | payload_hash | SEMANTICALLY_EQUIVALENT / UNKNOWN_PROVENANCE | MAJOR | 端到端 canonicalization 强制点 |
| K-03 | merkle_root | merkle_root / batch_root | SAME_ID_DIFFERENT_CONTENT（C++ legacy 残留） | HIGH | C++ BatchRoot/IsLegacyBatch 处置 |
| K-04 | schema_id | schema_id / SchemaProfile | RUNTIME_SOURCE_DRIFT | MAJOR | 消除 v2xlight 双实现 |
| K-05 | fingerprint | SHA256_SPKI_DER / SHA256_AEGIS_ECDH_P256_SEC1 | IDENTICAL_COPY（转换期未结） | MINOR | 转换期结束裁定 |
| K-06 | digest | kel_event_said_ref / CompatDigest / stateDigest | UNKNOWN_PROVENANCE / IDENTICAL_COPY | MAJOR | KERI 线 profile 登记 |

**计数（Area K）：6 条；CRITICAL=1, HIGH=1, MAJOR=3, MINOR=1**

---

## 3. 三领域总计数

| Area | 条目 | CRITICAL | HIGH | MAJOR | MINOR |
|---|---|---|---|---|---|
| B 协议 | 9 | 1 | 2 | 4 | 2 |
| C 错误码 | 10 | 0 | 3 | 6 | 1 |
| K 哈希 | 6 | 1 | 1 | 3 | 1 |
| **合计** | **25** | **2** | **6** | **13** | **4** |

## 4. 特殊问题回答（Q3 / Q4 / Q10）

- **Q3 有没有同协议版本不同内容？** 有，两处：(1) 迁移 Version 100-109 在不同分支映射不同 Name+内容（kb 线 vs rm2-gc-01-r0，main 止于 102，bugfix 独有 109）——live DB 已按 kb 变体 103-108 + 109 应用；(2) AEGIS-PROTOCOL-V1 协议库在 cloud-api 与 cloud-workers 两副本语义分叉（错误码集合、OTA 阶段归一化、verify 实现不同）。
- **Q4 有没有同 error code 不同语义？** 有：AUTH_REVOKED/AUTH_EXPIRED 同时表示 Digital Key grant 撤销/过期与 Gateway binding 撤销/过期（双域同码）；另有 replay 7 拼写、签名无效 4 拼写、mismatch/撤销重叠族。
- **Q10 有没有 canonical source 存在但生产使用 shadow copy（协议/哈希层面）？** 有：(1) packages/canonical 被 keriwire.go 声明为唯一中继线契约，但 cloud-api/workers 的 AEGIS-PROTOCOL-V1 原语（签名/哈希/指纹/状态）全部以 internal/protocol 自建副本实现，未 import canonical；(2) cloud-workers-go/vendor/aegisdrive/canonical 为不完整快照（缺 keriwire.go/signed_operation.go）；(3) registry/error-codes.csv + schema-registry.yaml + crypto-registry.yaml 被 canonical 引用但不存在，Go 硬编码 map 成为事实注册表；(4) C++ 保留已被 Go/DB/文档声明删除的 batch_root/IsLegacyBatch legacy 接受路径。
