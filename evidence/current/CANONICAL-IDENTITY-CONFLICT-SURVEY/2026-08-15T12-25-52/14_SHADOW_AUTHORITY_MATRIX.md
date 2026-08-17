# 14_SHADOW_AUTHORITY_MATRIX

> Survey: CANONICAL-IDENTITY-CONFLICT-SURVEY / X-CROSS-CUTTING (14)
> Date: 2026-08-15T12:25:52 | Mode: STRICT READ-ONLY
> 问题: “canonical 已存在但生产代码读旧副本” —— 逐项核对 packages/canonical（及 packages/protocol=authorityprotocol）存在时，worker/handler 是否仍 import 各自 internal 副本；error/state/hash 工具的 shadow。
> 全部证据基于 main 67e8ef23（其余 ref 的 internal/protocol 与 canonical 同 hash，见 M13）。

## 1. 矩阵

| OBJECT | DECLARED_CANONICAL | ACTUAL_RUNTIME_SOURCE | CALLERS | SHADOW_SOURCE | STATUS |
|---|---|---|---|---|---|
| 操作生命周期状态机（16 态） | packages/canonical/operationstate/operationstate.go（文件头自述 “SINGLE canonical Operation Lifecycle”，frozen 2026-08-15） | cloud-api-go: internal/application/operationssvc/service.go、internal/http/handlers/digital_key_ops.go、v2x_ops.go；cloud-workers-go: internal/settlement/store.go —— 全部 import aegisdrive/canonical/operationstate | 上述 4 文件 | cloud-workers-go/internal/ota/e2e_opid.go:31-34 硬编码 operationStateOrder（16 态同序，注释自认 “mirrors … exactly as settlement/store.go enforces it”） | MIXED_AUTHORITY（主路径用 canonical；OTA 生产链 e2e_opid.go 保留硬编码副本） |
| 操作状态词汇（前端） | 同上 | apps/console-web/src/types/semantic/control.ts:128（16 态数组）、src/utils/semantic.ts:41-45（展示映射） | 前端 UI | 前端独立副本（display 用途） | NAMESPACE_SAFE_REUSE（展示层；若语义漂移会误导 UI） |
| 错误码注册表 | packages/canonical/errorcodes.go GlobalErrorCodes()（12 条，“frozen”，注释声明镜像 registry/error-codes.csv） | **0 个 runtime 调用者**（grep 全仓仅定义处与 vendor 副本）；实际 HTTP/服务错误走 apps/cloud-api-go/internal/protocol/errors.go（28 条常量）+ authorityruntime/ports.go 类型化错误（nonceReplayError） | protocol.Err*/ErrorResponse：evidencesvc、gatewaysigrig、evidence handlers、gateway_signature、crypto/public_key 等 | internal/protocol/errors.go（28 条，含 P2-1 扩展）与 canonical 12 条码**集合不同**：NONCE_REPLAY vs NONCE_REPLAY_DETECTED、CHAIN_UNAVAILABLE vs CHAIN_QUORUM_LOST | CANONICAL_BYPASSED（声明 canonical 注册表无 runtime 消费者；runtime 用 app 内 protocol 副本） |
| 协议原语（CanonicalJSON/签名/指纹/证据哈希/merkle） | packages/canonical（CBOR envelope: cbor.go/envelope.go/schema.go; schema.go 声明 AEGIS-DETERMINISTIC-CBOR-V1） | cloud-api-go/cloud-workers-go internal/protocol（canonical_json.go=JCS 子集、signature.go、fingerprint.go、evidence_hash.go、merkle.go；文件头自述 “authoritative Go implementation of the contract”=aegisdrive_protocol_contract_v1.md） | 证据链：evidencesvc、evidence worker（worker.go/raw.go）、v2x/policy.go、gateway_signature；权威链：authorityruntime（用 packages/canonical envelope/keriwire） | internal/protocol 全套（canonical_json/fingerprint/signature/evidence_hash/merkle/states/errors）与 packages/canonical 并行 | MIXED_AUTHORITY（两条权威并存：证据/签名路径读 internal/protocol，KERI/envelope 路径读 packages/canonical） |
| 证据哈希/merkle 工具 | packages/evidencev29（hashes.go/merkle.go，被 cloud-workers-go vendor+replace） | cloud-api-go internal/protocol/evidence_hash.go + merkle.go（独立实现，与 evidencev29 不同 hash 集） | 见上（evidence 路径） | internal/protocol/evidence_hash.go、merkle.go（api 版 2ce3edfbf796 ≠ workers 版 c915007ea5af，双 app 亦不同） | MIXED_AUTHORITY / SAME_ID_DIFFERENT_CONTENT（双实现，跨 app 不一致） |
| 状态常量（Evidence/OTA/V2X/DK/Command） | packages/canonical/operationstate（16 态 operation） | internal/protocol/states.go（api 版 08f0edafb959 ≠ workers 版 46a9c1d1c015）；evidencev29/settlement.go（SettlementState=ANCHOR_PENDING…）；otaupgrade/types.go（SETTLEMENT_PENDING） | 各 app 的 evidence/ota/settlement 路径 | 多份并行状态词汇（不同域状态机字符串重叠） | MIXED_AUTHORITY（域不同可视为 NAMESPACE_SAFE_REUSE，但字符串常量重叠需治理裁定） |
| vendor 快照 | packages/canonical、packages/trust、packages/otaupgrade、packages/evidencev29 | cloud-workers-go/vendor/aegisdrive/{canonical,trust,otaupgrade,evidencev29} —— modules.txt 全部 “=> ../../packages/*” replace，构建（Dockerfile -mod=vendor）实际读 packages/* | worker 二进制（ota/evidence/anchor/v2x 等 9 个） | vendor 副本=packages 的 IDENTICAL_COPY 子集（canonical 缺 keriwire.go/operationstate/；evidencev29 coordinator_test.go 与 packages 版 DIFF） | CANONICAL_USED（构建走 replace）+ STALE_COPY（vendor 目录是陈旧残留，与 packages 会漂移且缺新文件；若删除 replace 会编译失败） |
| C++ 网关协议实现 | internal/protocol（Go，契约 aegisdrive_protocol_contract_v1.md） | apps/gateway-cpp/{include,src}/protocol/protocol_contract.{hpp,cpp} + message_envelope.cpp（文件头自述 “C++ Gateway mirrors them”） | gateway-cpp 运行时 | C++ 镜像实现 | NAMESPACE_SAFE_REUSE（文档化 mirror；跨语言需人工同步） |

## 2. Q10 回答（本矩阵部分）

Q10: 有没有 canonical source 存在但生产使用 shadow copy？

**有（部分对象）**：
- 错误码：packages/canonical/errorcodes.go 存在且自述 frozen/canonical，但 **0 个 runtime 调用者**——生产实际使用 app 内 internal/protocol/errors.go（28 条）与 authorityruntime 类型化错误。→ CANONICAL_BYPASSED。
- 操作状态机：canonical operationstate **已被主路径使用**（CANONICAL_USED），但 OTA 生产链 e2e_opid.go 与前端仍保留硬编码副本 → MIXED_AUTHORITY。
- 协议原语/merkle：证据路径仍读 internal/protocol 副本（与 packages/canonical 并行）→ MIXED_AUTHORITY。
- vendor 快照：陈旧 STALE_COPY 但构建实际走 packages（replace），不影响运行时正确性。

SHADOW_AUTHORITY_COUNT（本领域）: 4（错误码 CANONICAL_BYPASSED；状态机 MIXED；协议原语 MIXED；merkle 双实现）。全领域计数见最终汇总。

## 3. 证据（PATH + REF + SHA256 前缀）

- packages/canonical/errorcodes.go @ 67e8ef23: b28bdaf73f48；GlobalErrorCodes 无调用者（grep -rn "GlobalErrorCodes" 67e8ef23 -- apps/** packages/** 仅定义/ vendor 副本）
- apps/cloud-api-go/internal/protocol/errors.go @ 67e8ef23: 4eca2b2e0b40（28 码）；apps/cloud-workers-go/internal/protocol/errors.go: 1d58ae5c9651（17 码，缺 P2-1 11 码）
- apps/cloud-api-go/internal/protocol/canonical_json.go @ 67e8ef23: a9fc11b7db6e（JCS）；packages/canonical/schema.go: 1e399f158c1e（CBOR AEGIS-DETERMINISTIC-CBOR-V1）
- packages/canonical/operationstate/operationstate.go @ 67e8ef23: f1f9ea6d63f8；importers: apps/cloud-api-go/internal/application/operationssvc/service.go、apps/cloud-workers-go/internal/settlement/store.go
- SHADOW: apps/cloud-workers-go/internal/ota/e2e_opid.go:31-34（operationStateOrder 16 态）；apps/console-web/src/utils/semantic.ts:41-45
- vendor: apps/cloud-workers-go/vendor/modules.txt（aegisdrive/canonical => ../../packages/canonical 等 4 条 replace）；vendor/aegisdrive/canonical/ 缺 operationstate/、keriwire.go；vendor/aegisdrive/evidencev29/coordinator_test.go ca5df59e41 ≠ packages 版 9012d18b53
- Dockerfile: apps/cloud-workers-go/Dockerfile（go build -mod=vendor）
- C++ mirror: apps/gateway-cpp/include/aegisdrive_gateway/protocol/protocol_contract.hpp @ 67e8ef23: c0091a44aeb9