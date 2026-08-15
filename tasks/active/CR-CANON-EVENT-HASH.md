# TASK: CR-CANON-EVENT-HASH event_hash 公式统一

## 状态
| decision_status | RATIFIED（D7） | implementation_status | NOT_STARTED |
| registry 依据 | CLASS.HASH_PROFILE + event_hash{}（owner=EVIDENCE+PROTOCOL） |

## 目标
冻结唯一公式 event_hash_v1 = H(canonical_encode(EventHashInputV1))（input fields/field order/type encoding/string-byte encoding/null/empty/numeric/timestamp/normalization/algorithm/domain-version tag 全部冻结）；三套历史公式获得显式 legacy ID，不再共用 event_hash 名称。

## 范围
- 冻结规范文档（EventHashInputV1 字段集/顺序/编码/规范化 + 版本标签）
- packages/canonical 或 packages/authorityprotocol 单一实现
- 三处历史实现（internal/protocol、evidencev29、aegistrust-gateway）适配为调用单一实现或标记 legacy
- 兼容测试：旧数据哈希可按 legacy ID 校验；新写入必须 v1

## 禁止
- 继续允许各服务自拼字符串算 hash；同"event_hash"名指多公式

## 验收
1. 公式规范冻结（含 11 项冻结面）；2. 单实现就位；3. 三 legacy 实现收敛/标记；4. 同一事件在三链路算出相同 v1 摘要（回归测试）。
