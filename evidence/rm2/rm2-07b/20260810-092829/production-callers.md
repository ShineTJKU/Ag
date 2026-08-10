# RM2-07B Production Callers（生产接线点）

## HTTP 生产入口
- POST /api/v1/ota/oem/approvers            -> handlers.ota_oem.RegisterOEMApprover
  （admin/ops 注册独立 OEM_APPROVER 主体，router.go 第 153 行，Auth middleware 保护）
- POST /api/v1/ota/oem/release-proposals     -> handlers.ota_oem.RegisterReleaseProposal
  （supplier-facing 登记 Release Proposal，router.go 第 79 行，无 admin JWT 要求）
- POST /api/v1/ota/oem/approve               -> handlers.ota_oem.ApplyOEMApproval
  （OEM-facing 提交 signed approval，router.go 第 78 行；admin JWT 呈现即 DENY 冒充）

## 内部门（authorityruntime）
- authorityruntime.OEMApprovalGate.AuthorizeApproval()
  顺序：identity-type -> release-match -> replay -> signature(记 signature_valid) -> eligibility
  五阶全部通过才 RECORD approval（INSERT ota_release_approvals + proposal -> APPROVED，事务原子）
- reason 语义：
  IDENTITY_TYPE_MISMATCH（admin 冒充 / 非 OEM 主体）
  RELEASE_MISMATCH（wrong release：proposal 缺失 / supplier 不匹配 / digest 不匹配）
  REPLAY_DETECTED（同 release_digest+supplier+policy_version 已 approval）
  AUTH_SIGNATURE_INVALID（strict low-S 失败 / 缺 key / 缺 sig）
  ELIGIBILITY_REVOKED（OEM own status 或 OTA-domain eligibility 非 ACTIVE，fail-closed）
  DEPENDENCY_UNAVAILABLE（BLOCKED）

## Eligibility 读取
- authorityruntime.SQLEligibilityAdapter.ResolveForSubject(OEM_APPROVER, domain=ota)
  （RM2-03A EligibilityPort；eligibility_profiles.subject_type="OEM_APPROVER"）

## 存储（migration up87）
- ota_approvers（oem_approver_id/identity_id/status/eligibility_profile_id/organization_digest/timestamps）
- ota_release_proposals（proposal_id/release_id/supplier_id/identity_id/release_digest/status，release_id UNIQUE）
- ota_release_approvals（approval_id/release_id/supplier_id/release_digest/policy_version/
  oem_approver_id/identity_id/decision/approval_replay_guard/approved_at；
  UNIQUE(release_digest, supplier_id, policy_version) = DB 层 replay 守卫）

## 注册号
- migration 87：RM2 RESERVED 80..82∪84..89 域内（当前 registry max=86，87 为下一自由 reserved 号），
  卡片 claim 已登记（owner RM2-07B）。
