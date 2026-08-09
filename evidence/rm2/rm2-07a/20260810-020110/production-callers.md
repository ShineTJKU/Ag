# RM2-07A Production Callers（生产接线点）

- HTTP 生产入口:
  - POST /api/v1/ota/suppliers            -> handlers.ota_supplier.RegisterSupplier（admin 注册独立 supplier 主体）
  - POST /api/v1/ota/suppliers/precheck-proposal -> handlers.ota_supplier.PrecheckSupplierProposal（提案前置门）
- 内部门:
  - authorityruntime.SupplierGate.AuthorizeProposal()（identity-type -> signature(记 signature_valid) -> eligibility 三阶 fail-closed）
- Eligibility 读取:
  - authorityruntime.SQLEligibilityAdapter.ResolveForSubject(SUPPLIER, domain=ota)（RM2-03A EligibilityPort capability 读侧扩展）
- 存储:
  - migration up86: ota_suppliers（supplier_id/identity_id/status/eligibility_profile_id/organization_digest/timestamps）
  - eligibility_profiles（RM2-03A 已有，subject_type=SUPPLIER）
（run #27 重放补档，未改接线）
