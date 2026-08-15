# AegisDrive API Route Inventory (AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1)

Generated: 2026-08-15T18:42:43.637Z

Baseline (Runtime V1): `c2b1c981` — Current HEAD: `80e12063`

Total production routes: **176**

| API-ID | METHOD | PATH | AUTH | PERMISSION | DOMAIN | SERVICE |
|---|---|---|---|---|---|---|
| API-RUNTIMEHEALTH-001 | GET | `/health` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-002 | GET | `/health/governance` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-003 | GET | `/api/v1/system/health` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-004 | GET | `/api/v1/database/status` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-005 | GET | `/api/v1/storage/status` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-006 | GET | `/api/v1/chain/status` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-007 | GET | `/api/v1/chain/contracts` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-008 | GET | `/api/v1/chain/block/latest` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-009 | GET | `/api/v1/chain/tx/{txHash}` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-010 | GET | `/api/v1/chain/peers` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-011 | GET | `/api/v1/chain/metrics/summary` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-012 | GET | `/api/v1/system/topology` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-013 | GET | `/api/v1/besu/client-version` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-014 | GET | `/api/v1/besu/network` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-015 | GET | `/api/v1/besu/block/latest` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-016 | GET | `/api/v1/besu/peers` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-017 | GET | `/api/v1/besu/validators` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-018 | GET | `/api/v1/besu/pending-votes` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-019 | GET | `/api/v1/besu/permissioning/nodes` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-020 | GET | `/api/v1/besu/permissioning/accounts` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-021 | GET | `/api/v1/besu/metrics/summary` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-022 | POST | `/api/v1/besu/permissioning/nodes/propose-add` | NONE | - | Runtime/Health | cloud-api-go |
| API-RUNTIMEHEALTH-023 | POST | `/api/v1/besu/permissioning/nodes/propose-remove` | NONE | - | Runtime/Health | cloud-api-go |
| API-GATEWAY-001 | POST | `/api/v1/gateways/enroll` | NONE | - | Gateway | cloud-api-go |
| API-GATEWAY-002 | GET | `/api/v1/gateways/{gateway_id}/profile` | OPTIONAL_GATEWAY_SIGNATURE | - | Gateway | cloud-api-go |
| API-OTA-001 | GET | `/api/v1/ota/releases/{release_id}/manifest` | OPTIONAL_GATEWAY_SIGNATURE | - | OTA | cloud-api-go |
| API-OTA-002 | POST | `/api/v1/ota/suppliers/precheck-proposal` | OPTIONAL_GATEWAY_SIGNATURE | - | OTA | cloud-api-go |
| API-OTA-003 | POST | `/api/v1/ota/oem/approve` | OPTIONAL_GATEWAY_SIGNATURE | - | OTA | cloud-api-go |
| API-GATEWAY-003 | POST | `/api/v1/gateways/heartbeat` | GATEWAY_SIGNATURE | - | Gateway | cloud-api-go |
| API-EVIDENCE-001 | POST | `/api/v1/evidence/events` | GATEWAY_SIGNATURE | - | Evidence | cloud-api-go |
| API-GATEWAY-004 | POST | `/api/v1/gateway/execution-result` | GATEWAY_SIGNATURE | - | Gateway | cloud-api-go |
| API-OTA-004 | POST | `/api/v1/ota/releases/{release_id}/key-grant` | GATEWAY_SIGNATURE | - | OTA | cloud-api-go |
| API-OTA-005 | GET | `/api/v1/ota/releases/{release_id}/chunks/{index}` | GATEWAY_SIGNATURE | - | OTA | cloud-api-go |
| API-AUTH-001 | POST | `/api/v1/auth/login` | GATEWAY_SIGNATURE | - | Auth | cloud-api-go |
| API-AUTH-002 | POST | `/api/v1/auth/logout` | JWT | - | Auth | cloud-api-go |
| API-AUTH-003 | GET | `/api/v1/auth/me` | JWT | - | Auth | cloud-api-go |
| API-AUTH-004 | GET | `/api/v1/auth/roles` | JWT | user:manage | Auth | cloud-api-go |
| API-AUTH-005 | GET | `/api/v1/auth/users` | JWT | user:manage | Auth | cloud-api-go |
| API-AUTH-006 | POST | `/api/v1/auth/users` | JWT | user:manage | Auth | cloud-api-go |
| API-AUTH-007 | PATCH | `/api/v1/auth/users/{id}/status` | JWT | user:manage | Auth | cloud-api-go |
| API-AUTH-008 | DELETE | `/api/v1/auth/users/{id}` | JWT | user:manage | Auth | cloud-api-go |
| API-AUTH-009 | GET | `/api/v1/auth/permissions` | JWT | user:manage | Auth | cloud-api-go |
| API-VEHICLE-001 | POST | `/api/v1/vehicles/register` | JWT | - | Vehicle | cloud-api-go |
| API-VEHICLE-002 | GET | `/api/v1/fleet/vehicles` | JWT | fleet:read | Vehicle | cloud-api-go |
| API-VEHICLE-003 | GET | `/api/v1/fleet/gateways` | JWT | fleet:read | Vehicle | cloud-api-go |
| API-VEHICLE-004 | GET | `/api/v1/fleet/topology` | JWT | fleet:read | Vehicle | cloud-api-go |
| API-VEHICLE-005 | GET | `/api/v1/fleet/live-status` | JWT | fleet:read | Vehicle | cloud-api-go |
| API-VEHICLE-006 | GET | `/api/v1/fleet/gateway-bindings` | JWT | fleet:read | Vehicle | cloud-api-go |
| API-VEHICLE-007 | GET | `/api/v1/fleet/status` | JWT | fleet:read | Vehicle | cloud-api-go |
| API-VEHICLE-008 | GET | `/api/v1/fleet/ota-distribution` | JWT | fleet:read | Vehicle | cloud-api-go |
| API-VEHICLE-009 | GET | `/api/v1/fleet/security-stream` | JWT | fleet:read | Vehicle | cloud-api-go |
| API-GATEWAY-005 | GET | `/api/v1/gateways/{gateway_id}/runtime` | JWT | fleet:read | Gateway | cloud-api-go |
| API-RUNTIMEHEALTH-024 | GET | `/api/v1/runtime/matrix` | JWT | governance:read | Runtime/Health | cloud-api-go |
| API-VX-001 | GET | `/api/v1/v2x/candidates` | JWT | v2x:read | V2X | cloud-api-go |
| API-VX-002 | POST | `/api/v1/v2x/candidates/clear` | JWT | v2x:manage | V2X | cloud-api-go |
| API-VX-003 | GET | `/api/v1/v2x/reputation` | JWT | v2x:read | V2X | cloud-api-go |
| API-DIGITALKEY-001 | GET | `/api/v1/digital-key/status` | JWT | digital-key:read | Digital Key | cloud-api-go |
| API-RUNTIMEHEALTH-025 | GET | `/api/v1/deployment/status` | JWT | governance:read | Runtime/Health | cloud-api-go |
| API-DIGITALKEY-002 | POST | `/api/v1/digital-key/authorizations` | JWT | digital-key:operate | Digital Key | cloud-api-go |
| API-DIGITALKEY-003 | GET | `/api/v1/digital-key/authorizations` | JWT | digital-key:read | Digital Key | cloud-api-go |
| API-DIGITALKEY-004 | POST | `/api/v1/digital-key/authorizations/{key_id}/revoke` | JWT | digital-key:revoke | Digital Key | cloud-api-go |
| API-DIGITALKEY-005 | POST | `/api/v1/digital-key/offline-lease/issue` | JWT | digital-key:operate | Digital Key | cloud-api-go |
| API-DIGITALKEY-006 | POST | `/api/v1/digital-key/offline-lease/reconcile` | JWT | digital-key:operate | Digital Key | cloud-api-go |
| API-OTA-006 | POST | `/api/v1/ota/releases/upload` | JWT | ota:upload | OTA | cloud-api-go |
| API-OTA-007 | GET | `/api/v1/ota/releases/` | JWT | ota:read | OTA | cloud-api-go |
| API-OTA-008 | GET | `/api/v1/ota/releases/{release_id}` | JWT | ota:read | OTA | cloud-api-go |
| API-OTA-009 | GET | `/api/v1/ota/releases/{release_id}/chunks` | JWT | ota:read | OTA | cloud-api-go |
| API-OTA-010 | POST | `/api/v1/ota/releases/{release_id}/publish` | JWT | ota:publish | OTA | cloud-api-go |
| API-OTA-011 | POST | `/api/v1/ota/releases/{release_id}/revoke` | JWT | ota:revoke | OTA | cloud-api-go |
| API-OTA-012 | POST | `/api/v1/ota/releases/{release_id}/anchor` | JWT | ota:anchor | OTA | cloud-api-go |
| API-OTA-013 | DELETE | `/api/v1/ota/releases/{release_id}` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-014 | POST | `/api/v1/ota/suppliers` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-015 | POST | `/api/v1/ota/oem/approvers` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-016 | POST | `/api/v1/ota/oem/release-proposals` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-017 | POST | `/api/v1/ota/ecus/bind-target` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-018 | POST | `/api/v1/ota/ecus` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-019 | POST | `/api/v1/ota/permits/pre-state` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-020 | POST | `/api/v1/ota/permits/issue` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-021 | POST | `/api/v1/ota/access-grants` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-022 | GET | `/api/v1/ota/campaigns` | JWT | ota:read | OTA | cloud-api-go |
| API-OTA-023 | POST | `/api/v1/ota/campaigns` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-024 | GET | `/api/v1/ota/campaigns/{campaignId}` | JWT | ota:read | OTA | cloud-api-go |
| API-OTA-025 | POST | `/api/v1/ota/campaigns/{campaignId}/start` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-026 | POST | `/api/v1/ota/campaigns/{campaignId}/pause` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-027 | POST | `/api/v1/ota/campaigns/{campaignId}/revoke` | JWT | ota:manage | OTA | cloud-api-go |
| API-EVIDENCE-002 | GET | `/api/v1/evidence/status` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-003 | GET | `/api/v1/evidence/events` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-004 | GET | `/api/v1/evidence/events/{evidence_id}` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-005 | GET | `/api/v1/evidence/batches` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-006 | GET | `/api/v1/evidence/pending` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-007 | POST | `/api/v1/evidence/verify-chain` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-008 | POST | `/api/v1/evidence/anchor` | JWT | evidence:write | Evidence | cloud-api-go |
| API-EVIDENCE-009 | POST | `/api/v1/evidence/batch-anchor` | JWT | evidence:write | Evidence | cloud-api-go |
| API-EVIDENCE-010 | POST | `/api/v1/evidence/recover-pending` | JWT | evidence:write | Evidence | cloud-api-go |
| API-EVIDENCE-011 | POST | `/api/v1/evidence/tamper-check` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-012 | POST | `/api/v1/evidence/batches/{batchId}/verify-integrity` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-013 | GET | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof` | JWT | evidence:read | Evidence | cloud-api-go |
| API-EVIDENCE-014 | POST | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof` | JWT | evidence:read | Evidence | cloud-api-go |
| API-GOVERNANCE-001 | GET | `/api/v1/governance/audit` | JWT | audit:read | Governance | cloud-api-go |
| API-GOVERNANCE-002 | POST | `/api/v1/governance/audit` | JWT | governance:write | Governance | cloud-api-go |
| API-GOVERNANCE-003 | GET | `/api/v1/governance/entities` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-004 | POST | `/api/v1/governance/entities/register` | JWT | governance:write | Governance | cloud-api-go |
| API-GOVERNANCE-005 | POST | `/api/v1/governance/entities/{id}/revoke` | JWT | governance:write | Governance | cloud-api-go |
| API-GOVERNANCE-006 | GET | `/api/v1/governance/identities` | JWT | identity:read | Governance | cloud-api-go |
| API-GOVERNANCE-007 | GET | `/api/v1/governance/identities/{entityId}` | JWT | identity:read | Governance | cloud-api-go |
| API-GOVERNANCE-008 | GET | `/api/v1/governance/trusted-nodes` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-009 | GET | `/api/v1/governance/authorizations` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-010 | GET | `/api/v1/governance/authorizations/expiring` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-011 | GET | `/api/v1/governance/authorizations/{grantId}` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-012 | POST | `/api/v1/governance/authorizations/{id}/revoke` | JWT | binding:revoke | Governance | cloud-api-go |
| API-GOVERNANCE-013 | GET | `/api/v1/governance/revocations` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-014 | GET | `/api/v1/governance/trust-view` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-015 | GET | `/api/v1/governance/trust-events` | JWT | audit:read | Governance | cloud-api-go |
| API-GOVERNANCE-016 | GET | `/api/v1/governance/trust-events/{subject_id}` | JWT | audit:read | Governance | cloud-api-go |
| API-GOVERNANCE-017 | POST | `/api/v1/governance/publishers/authorize` | JWT | governance:write | Governance | cloud-api-go |
| API-GOVERNANCE-018 | POST | `/api/v1/governance/vehicles/authorize` | JWT | governance:write | Governance | cloud-api-go |
| API-OPERATIONSAUDIT-001 | GET | `/api/v1/audit/user-operations` | JWT | audit:read | Operations/Audit | cloud-api-go |
| API-OPERATIONSAUDIT-002 | GET | `/api/v1/audit/unified` | JWT | audit:read | Operations/Audit | cloud-api-go |
| API-OPERATIONSAUDIT-003 | GET | `/api/v1/audit/aud-status` | JWT | audit:read | Operations/Audit | cloud-api-go |
| API-OPERATIONS-001 | GET | `/api/v1/ops/entities/{entity_id}/panorama` | JWT | governance:read | Operations | cloud-api-go |
| API-OPERATIONS-002 | GET | `/api/v1/operations/{operation_id}` | JWT | governance:read | Operations | cloud-api-go |
| API-RUNTIMEHEALTH-026 | GET | `/api/v1/system/ops/health-matrix` | JWT | governance:read | Runtime/Health | cloud-api-go |
| API-OTA-028 | POST | `/api/v1/ota/campaigns/precheck` | JWT | ota:manage | OTA | cloud-api-go |
| API-OTA-029 | GET | `/api/v1/ota/campaigns/{campaignId}/ops-detail` | JWT | ota:read | OTA | cloud-api-go |
| API-OTA-030 | GET | `/api/v1/ota/campaigns/{campaignId}/tasks` | JWT | ota:read | OTA | cloud-api-go |
| API-OTA-031 | POST | `/api/v1/ota/campaigns/{campaignId}/actions` | JWT | ota:manage | OTA | cloud-api-go |
| API-DIGITALKEY-007 | GET | `/api/v1/digital-key/ops/requests` | JWT | digital-key:read | Digital Key | cloud-api-go |
| API-DIGITALKEY-008 | POST | `/api/v1/digital-key/ops/requests` | JWT | digital-key:operate | Digital Key | cloud-api-go |
| API-DIGITALKEY-009 | GET | `/api/v1/digital-key/ops/requests/{request_id}` | JWT | digital-key:read | Digital Key | cloud-api-go |
| API-DIGITALKEY-010 | POST | `/api/v1/digital-key/ops/requests/{request_id}/decision` | JWT | digital-key:operate | Digital Key | cloud-api-go |
| API-DIGITALKEY-011 | GET | `/api/v1/digital-key/ops/grants` | JWT | digital-key:read | Digital Key | cloud-api-go |
| API-DIGITALKEY-012 | GET | `/api/v1/digital-key/ops/grants/{grant_id}` | JWT | digital-key:read | Digital Key | cloud-api-go |
| API-DIGITALKEY-013 | POST | `/api/v1/digital-key/ops/grants/{grant_id}/revoke` | JWT | digital-key:revoke | Digital Key | cloud-api-go |
| API-DIGITALKEY-014 | GET | `/api/v1/digital-key/ops/audit-timeline` | JWT | audit:read | Digital Key | cloud-api-go |
| API-VX-004 | GET | `/api/v1/v2x/ops/candidates` | JWT | v2x:read | V2X | cloud-api-go |
| API-VX-005 | POST | `/api/v1/v2x/ops/candidates` | JWT | v2x:manage | V2X | cloud-api-go |
| API-VX-006 | GET | `/api/v1/v2x/ops/candidates/{candidate_id}` | JWT | v2x:read | V2X | cloud-api-go |
| API-VX-007 | POST | `/api/v1/v2x/ops/candidates/{candidate_id}/action` | JWT | v2x:manage | V2X | cloud-api-go |
| API-VX-008 | POST | `/api/v1/v2x/ops/candidates/{candidate_id}/support` | JWT | v2x:manage | V2X | cloud-api-go |
| API-VX-009 | GET | `/api/v1/v2x/ops/events` | JWT | v2x:read | V2X | cloud-api-go |
| API-VX-010 | GET | `/api/v1/v2x/ops/reputation/{subject_id}` | JWT | v2x:read | V2X | cloud-api-go |
| API-GOVERNANCE-019 | GET | `/api/v1/governance/ops/reputation/{subject_id}` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-020 | GET | `/api/v1/governance/ops/reputation-events` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-021 | POST | `/api/v1/governance/ops/reputation/{subject_id}/checkpoint` | JWT | governance:write | Governance | cloud-api-go |
| API-GOVERNANCE-022 | POST | `/api/v1/governance/ops/reputation/{subject_id}/event` | JWT | governance:write | Governance | cloud-api-go |
| API-GOVERNANCE-023 | GET | `/api/v1/governance/ops/reputation-checkpoints/{checkpoint_id}` | JWT | governance:read | Governance | cloud-api-go |
| API-GOVERNANCE-024 | GET | `/api/v1/governance/ops/trust-events` | JWT | audit:read | Governance | cloud-api-go |
| API-OPERATIONS-003 | GET | `/api/v1/reports/runs` | JWT | audit:read | Operations | cloud-api-go |
| API-OPERATIONS-004 | GET | `/api/v1/reports/latest` | JWT | audit:read | Operations | cloud-api-go |
| API-OPERATIONS-005 | GET | `/api/v1/reports/files/{filename}` | JWT | audit:read | Operations | cloud-api-go |
| API-GOVERNANCEPROJECTION-001 | POST | `/api/v2/control/events` | JWT | identity:control | Governance/Projection | cloud-api-go |
| API-GOVERNANCEPROJECTION-002 | GET | `/api/v2/control/subjects/{id}` | JWT | identity:read | Governance/Projection | cloud-api-go |
| API-GOVERNANCEPROJECTION-003 | GET | `/api/v2/subjects/{id}/governance` | JWT | governance:read | Governance/Projection | cloud-api-go |
| API-GOVERNANCEPROJECTION-004 | GET | `/api/v2/subjects/{id}/capabilities` | JWT | governance:read | Governance/Projection | cloud-api-go |
| API-GOVERNANCEPROJECTION-005 | GET | `/api/v2/subjects/{id}/eligibility` | JWT | governance:read | Governance/Projection | cloud-api-go |
| API-GOVERNANCEPROJECTION-006 | GET | `/api/v2/authorizations/{id}` | JWT | governance:read | Governance/Projection | cloud-api-go |
| API-GOVERNANCEPROJECTION-007 | GET | `/api/v2/operations/{operation_id}` | JWT | governance:read | Governance/Projection | cloud-api-go |
| API-GOVERNANCEPROJECTION-008 | GET | `/api/v2/operations/{operation_id}/audit-bundle` | JWT | audit:read | Governance/Projection | cloud-api-go |
| API-CONSOLECPDL-001 | GET | `/console/vehicles` | JWT | governance:read | Console/CPDL | cloud-api-go |
| API-CONSOLECPDL-002 | GET | `/console/vehicles/{id}` | JWT | governance:read | Console/CPDL | cloud-api-go |
| API-CONSOLECPDL-003 | GET | `/console/vehicles/{id}/activity` | JWT | governance:read | Console/CPDL | cloud-api-go |
| API-GATEWAY-006 | GET | `/health/live` | NONE | - | Gateway | gateway-v2 |
| API-GATEWAY-007 | GET | `/health/ready` | NONE | - | Gateway | gateway-v2 |
| API-GATEWAY-008 | GET | `/api/v2/gateway/operations` | NONE | - | Gateway | gateway-v2 |
| API-GATEWAY-009 | GET | `/api/v2/gateway/operations/` | NONE | - | Gateway | gateway-v2 |
| API-GATEWAY-010 | GET | `/api/v2/gateway/presentation/snapshot` | NONE | - | Gateway | gateway-v2 |
| API-VEHICLEINGRESS-001 | GET | `/health` | NONE | - | Vehicle Ingress | vehicle-ingress-go |
| API-VEHICLEINGRESS-002 | POST | `/vehicle/session/hello` | NONE | - | Vehicle Ingress | vehicle-ingress-go |
| API-VEHICLEINGRESS-003 | POST | `/vehicle/messages/batch` | NONE | - | Vehicle Ingress | vehicle-ingress-go |
| API-VEHICLEINGRESS-004 | POST | `/vehicle/evidence/batch` | NONE | - | Vehicle Ingress | vehicle-ingress-go |
| API-VEHICLEINGRESS-005 | GET | `/vehicle/commands/poll` | NONE | - | Vehicle Ingress | vehicle-ingress-go |
| API-VEHICLEINGRESS-006 | POST | `/vehicle/commands/ack` | NONE | - | Vehicle Ingress | vehicle-ingress-go |
| API-KERIAUTHORITY-001 | POST | `/v1/events/verify` | NONE | - | KERI/Authority | keri-verifier-go |
| API-KERIAUTHORITY-002 | GET | `/v1/aids/{aid}/state` | NONE | - | KERI/Authority | keri-verifier-go |
| API-KERIAUTHORITY-003 | POST | `/v1/aids/{aid}/recover` | NONE | - | KERI/Authority | keri-verifier-go |
| API-GOVERNANCEPROJECTION-009 | GET | `/projection/state` | NONE | - | Governance/Projection | projection-worker |
