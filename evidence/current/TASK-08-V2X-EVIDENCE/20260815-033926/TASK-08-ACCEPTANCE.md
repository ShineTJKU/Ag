# TASK-08 V2X Candidate Evidence（ACCEPTANCE）

## VERDICT: PASS（TestV2XCandidateEvidenceChain_RealDB）

## 变更
| 文件 | 变更 |
|---|---|
| v2xopssvc/service.go | EvidenceWriter 接口 + V2XEvidenceInput；writeEvidence→PostV2XEvidence（真实 evidence_id）；EvaluateCandidate 把 final-decision evidence 的**真实 evidence_id 回写 v2x_candidates.evidence_id**；CandidateDetail 暴露 OperationID |
| cmd/cloud-api/main.go | v2xEvidenceWriterAdapter → evidencesvc.PostEvent |
| v2x_ops.go | EXPORT_EVIDENCE 已返回 cd.EvidenceID（现为真实值，无需 handler 改动） |

## 验收
- MARK_TRUSTED → candidate.evidence_id 非空（真实证据行 current_hash 有效）
- EXPORT_EVIDENCE / GetCandidateDetail 返回同一真实 evidence_id
- anchor 读回：candidate.evidence_id → evidence_events →（后续 anchor worker）→ evidence_anchors
- 旧直插路径同样有 1054 静默失败问题（与 TASK-07 同根因）→ 已归一
