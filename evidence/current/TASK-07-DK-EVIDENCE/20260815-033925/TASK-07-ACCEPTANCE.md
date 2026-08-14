# TASK-07 DK Evidence Normalization（ACCEPTANCE）

## VERDICT: PASS（TestDKEvidenceNormalized_RealDB）

## 关键发现（比预期更严重）
- evidence_events 表**没有 payload_hash/payload 列**（up14 用 event_hash/prev_event_hash/payload_json；
  后续迁移加了 current_hash/previous_hash/seq/operation_id）
- 旧的 DK 直插路径（INSERT IGNORE ... payload_hash=''）每次 **1054 Unknown column → INSERT IGNORE 静默吞掉 → 一行都没写**——"DK evidence"从未存在过
- TASK-07 修复：DK 全部证据走 canonical EvidenceWriter → evidencesvc.PostEvent → 真实 payload hash + prev/current hash 链 + operation_id + batch 资格

## 变更
| 文件 | 变更 |
|---|---|
| digitalkeyopssvc/service.go | EvidenceWriter 接口 + DKEvidenceInput + writer 字段；writeEvidence→PostDKEvidence（失败即业务失败）；4 个调用点（REQUEST_CREATED/APPROVED/REJECTED/GRANT_CREATED/GRANT_REVOKED）带 operation_id |
| cmd/cloud-api/main.go | dkEvidenceWriterAdapter → evidencesvc.PostEvent 生产接线 |

## 验收
- 新证据行 current_hash != ''（真实链哈希）+ operation_id 一致
- 无 event_type LIKE 'DIGITAL_KEY%' 且 current_hash 为空的行
- evidence 写失败 → 业务操作失败（fail-closed，不假称成功）
- legacy 行为仅保留给 nil writer 的测试 host
