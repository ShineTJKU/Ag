# BACKEND API INVENTORY (production router audit)
Source: apps/cloud-api-go/internal/http/router.go @ HEAD 5e55621f (branch feature/rm2-01b-keri-go)
Count: 213 GET + 100 POST registrations (chi), incl. nested groups. Grouped below.
Legend: AUTH: NONE / JWT (middleware.Auth) / GSIG (GatewaySignature) / OPT-GSIG / RBAC=<perm>
================================================================================

## A. UNAUTHENTICATED (health / gateway-facing / public auth)
| METHOD | PATH | HANDLER | AUTH |
|---|---|---|---|
| GET | /health | HealthCheck | NONE |
| GET | /health/governance | GovernanceHealth | NONE |
| GET | /api/v1/system/health | SystemHealth | NONE |
| GET | /api/v1/database/status | DatabaseStatus | NONE |
| GET | /api/v1/storage/status | StorageStatus | NONE |
| GET | /api/v1/chain/status | ChainStatus | NONE |
| GET | /api/v1/chain/contracts | GetChainContracts | NONE |
| GET | /api/v1/chain/block/latest | GetChainBlockLatest | NONE |
| GET | /api/v1/chain/tx/{txHash} | GetChainTx | NONE |
| GET | /api/v1/chain/peers | GetChainPeers | NONE |
| GET | /api/v1/chain/metrics/summary | GetChainMetricsSummary | NONE |
| GET | /api/v1/system/topology | SystemTopology | NONE |
| GET | /api/v1/besu/client-version | GetBesuClientVersion | NONE |
| GET | /api/v1/besu/network | GetBesuNetwork | NONE |
| GET | /api/v1/besu/block/latest | GetBesuBlockLatest | NONE |
| GET | /api/v1/besu/peers | GetBesuPeers | NONE |
| GET | /api/v1/besu/validators | GetBesuValidators | NONE |
| GET | /api/v1/besu/pending-votes | GetBesuPendingVotes | NONE |
| GET | /api/v1/besu/permissioning/nodes | GetBesuPermissioningNodes | NONE |
| GET | /api/v1/besu/permissioning/accounts | GetBesuPermissioningAccounts | NONE |
| GET | /api/v1/besu/metrics/summary | GetBesuMetricsSummary | NONE |
| POST | /api/v1/besu/permissioning/nodes/propose-add | PostBesuPermissioningNodesProposeAdd | NONE (Besu permissioning call) |
| POST | /api/v1/besu/permissioning/nodes/propose-remove | PostBesuPermissioningNodesProposeRemove | NONE (Besu permissioning call) |
| POST | /api/v1/gateways/enroll | EnrollGateway | NONE (proof-of-possession inside handler) |
| GET | /api/v1/gateways/{gateway_id}/profile | GetGatewayProfile | OPT-GSIG |
| GET | /api/v1/ota/releases/{release_id}/manifest | GetReleaseManifest | NONE (public metadata) |
| POST | /api/v1/ota/suppliers/precheck-proposal | PrecheckSupplierProposal | NONE |
| POST | /api/v1/ota/oem/approve | ApplyOEMApproval | NONE |
| POST | /api/v1/ota/oem/release-proposals | RegisterReleaseProposal | NONE |
| POST | /api/v1/ota/ecus/bind-target | BindTargetECU | NONE |
| POST | /api/v1/ota/ecus/execute-sim | ExecuteSimulatedInstall | NONE |
| POST | /api/v1/gateways/heartbeat | GatewayHeartbeat | GSIG |
| POST | /api/v1/evidence/events | PostEvidenceEvent | GSIG (Gateway evidence ingress) |
| POST | /api/v1/gateway/execution-result | PostExecutionResult | GSIG |
| POST | /api/v1/ota/releases/{release_id}/key-grant | KeyGrant | GSIG |
| GET | /api/v1/ota/releases/{release_id}/chunks/{index} | GetReleaseChunk | GSIG |
| POST | /api/v1/auth/login | Login | NONE (public) |

## B. JWT-PROTECTED (middleware.Auth) — WITHOUT explicit RBAC (verify intent)
| METHOD | PATH | HANDLER | AUTH |
|---|---|---|---|
| POST | /api/v1/auth/logout | Logout | JWT |
| GET | /api/v1/auth/me | Me | JWT |
| GET | /api/v1/auth/roles | ListRoles | JWT |
| GET | /api/v1/auth/users | ListUsers | JWT |
| GET | /api/v1/auth/permissions | ListPermissions | JWT |
| POST | /api/v1/vehicles/register | RegisterVehicle | JWT |
| GET | /api/v1/fleet/vehicles | ListVehicles | JWT |
| GET | /api/v1/fleet/gateways | ListGateways | JWT |
| GET | /api/v1/fleet/topology | FleetTopology | JWT |
| GET | /api/v1/fleet/live-status | FleetLiveStatus | JWT |
| GET | /api/v1/fleet/gateway-bindings | ListGatewayBindings | JWT |
| GET | /api/v1/fleet/status | FleetStatus | JWT |
| GET | /api/v1/fleet/ota-distribution | OTADistribution | JWT |
| GET | /api/v1/fleet/security-stream | SecurityStream | JWT |
| GET | /api/v1/gateways/{gateway_id}/runtime | GetGatewayRuntime | JWT |
| GET | /api/v1/runtime/matrix | RuntimeMatrix | JWT |
| GET | /api/v1/deployment/status | DeploymentStatus | JWT |
| GET | /api/v1/ops/entities/{entity_id}/panorama | GetEntityPanorama | JWT |
| GET | /api/v1/operations/{operation_id} | GetOperation | JWT |
| GET | /api/v1/system/ops/health-matrix | GetHealthMatrix | JWT |
| GET | /api/v1/reports/runs | ListTestRuns | JWT |
| GET | /api/v1/reports/latest | LatestReport | JWT |
| GET | /api/v1/reports/files/{filename} | GetReportFile | JWT |

## C. JWT + RBAC
| METHOD | PATH | HANDLER | RBAC |
|---|---|---|---|
| POST | /api/v1/auth/users | CreateUser | user:manage |
| PATCH | /api/v1/auth/users/{id}/status | UpdateUserStatus | user:manage |
| DELETE | /api/v1/auth/users/{id} | DeleteUser | user:manage |
| GET | /api/v1/v2x/candidates | GetV2XCandidates | v2x:read |
| POST | /api/v1/v2x/candidates/clear | ClearV2XCandidates | v2x:manage |
| GET | /api/v1/v2x/reputation | ListV2XReputation | v2x:read |
| GET | /api/v1/digital-key/status | DigitalKeyStatus | digital-key:read |
| POST | /api/v1/digital-key/authorizations | CreateDigitalKeyAuthorization | digital-key:operate |
| GET | /api/v1/digital-key/authorizations | ListDigitalKeyAuthorizations | digital-key:read |
| POST | /api/v1/digital-key/authorizations/{key_id}/revoke | RevokeDigitalKeyAuthorization | digital-key:revoke |
| POST | /api/v1/digital-key/offline-lease/issue | IssueOfflineDKLease | digital-key:operate |
| POST | /api/v1/digital-key/offline-lease/reconcile | ReconcileOfflineDK | digital-key:operate |
| POST | /api/v1/ota/releases/upload | UploadRelease | ota:upload |
| GET | /api/v1/ota/releases/ | ListReleases | ota:read |
| GET | /api/v1/ota/releases/{release_id} | GetRelease | ota:read |
| GET | /api/v1/ota/releases/{release_id}/chunks | ListReleaseChunks | ota:read |
| POST | /api/v1/ota/releases/{release_id}/publish | PublishRelease | ota:publish |
| POST | /api/v1/ota/releases/{release_id}/revoke | RevokeRelease | ota:revoke |
| POST | /api/v1/ota/releases/{release_id}/anchor | AnchorRelease | ota:anchor |
| DELETE | /api/v1/ota/releases/{release_id} | DeleteRelease | ota:manage |
| POST | /api/v1/ota/suppliers | RegisterSupplier | ota:manage |
| POST | /api/v1/ota/oem/approvers | RegisterOEMApprover | ota:manage |
| POST | /api/v1/ota/ecus | RegisterVehicleECU | ota:manage |
| POST | /api/v1/ota/permits/pre-state | RecordVehiclePreState | ota:manage |
| POST | /api/v1/ota/permits/issue | IssueOTAPermit | ota:manage |
| POST | /api/v1/ota/access-grants | CreateAccessGrant | ota:manage |
| GET | /api/v1/ota/campaigns | ListCampaigns | ota:read |
| POST | /api/v1/ota/campaigns | CreateCampaign | ota:manage |
| GET | /api/v1/ota/campaigns/{campaignId} | GetCampaign | ota:read |
| POST | /api/v1/ota/campaigns/{campaignId}/start | StartCampaign | ota:manage |
| POST | /api/v1/ota/campaigns/{campaignId}/pause | PauseCampaign | ota:manage |
| POST | /api/v1/ota/campaigns/{campaignId}/revoke | RevokeCampaign | ota:manage |
| POST | /api/v1/ota/campaigns/precheck | PrecheckCampaign | ota:manage |
| GET | /api/v1/ota/campaigns/{campaignId}/ops-detail | GetCampaignOpsDetail | ota:read |
| GET | /api/v1/ota/campaigns/{campaignId}/tasks | ListCampaignTasks | ota:read |
| POST | /api/v1/ota/campaigns/{campaignId}/actions | PostCampaignAction | ota:manage |
| GET | /api/v1/evidence/status | GetEvidenceStatus | evidence:read |
| GET | /api/v1/evidence/events | ListEvidenceEvents | evidence:read |
| GET | /api/v1/evidence/events/{evidence_id} | GetEvidenceEvent | evidence:read |
| GET | /api/v1/evidence/batches | ListEvidenceBatches | evidence:read |
| GET | /api/v1/evidence/pending | ListPendingEvidence | evidence:read |
| POST | /api/v1/evidence/verify-chain | VerifyEvidenceChain | evidence:read |
| POST | /api/v1/evidence/anchor | AnchorEvidence | evidence:write |
| POST | /api/v1/evidence/batch-anchor | BatchAnchor | evidence:write |
| POST | /api/v1/evidence/recover-pending | RecoverPending | evidence:write |
| POST | /api/v1/evidence/tamper-check | TamperCheck | evidence:read |
| POST | /api/v1/evidence/batches/{batchId}/verify-integrity | VerifyBatchIntegrity | evidence:read |
| GET | /api/v1/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof | GetMerkleProof | evidence:read |
| POST | /api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof | VerifyEventProof | evidence:read |
| GET | /api/v1/governance/audit | ListAuditLogs | audit:read |
| POST | /api/v1/governance/audit | CreateAuditLog | governance:write |
| GET | /api/v1/governance/entities | ListGovernanceEntities | governance:read |
| POST | /api/v1/governance/entities/register | RegisterEntity | governance:write |
| POST | /api/v1/governance/entities/{id}/revoke | RevokeEntity | governance:write |
| GET | /api/v1/governance/identities | ListIdentities | identity:read |
| GET | /api/v1/governance/identities/{entityId} | GetIdentity | identity:read |
| GET | /api/v1/governance/trusted-nodes | ListTrustedNodes | governance:read |
| GET | /api/v1/governance/authorizations | ListAuthorizations | governance:read |
| GET | /api/v1/governance/authorizations/expiring | ListAuthorizationsExpiring | governance:read |
| GET | /api/v1/governance/authorizations/{grantId} | GetAuthorization | governance:read |
| POST | /api/v1/governance/authorizations/{id}/revoke | RevokeAuthorization | binding:revoke |
| GET | /api/v1/governance/revocations | ListRevocations | governance:read |
| GET | /api/v1/governance/trust-view | GetTrustView | governance:read |
| GET | /api/v1/governance/trust-events | ListTrustEvents | audit:read |
| GET | /api/v1/governance/trust-events/{subject_id} | GetTrustEventsBySubject | audit:read |
| POST | /api/v1/governance/publishers/authorize | AuthorizePublisher | governance:write |
| POST | /api/v1/governance/vehicles/authorize | AuthorizeVehicle | governance:write |
| GET | /api/v1/audit/user-operations | ListUserOperationAuditLogs | audit:read |
| GET | /api/v1/audit/unified | GetUnifiedAudit | audit:read |
| GET | /api/v1/audit/aud-status | GetAudStatus | audit:read |
| GET | /api/v1/digital-key/ops/requests | ListDigitalKeyOpsRequests | digital-key:read |
| POST | /api/v1/digital-key/ops/requests | CreateDigitalKeyOpsRequest | digital-key:operate |
| GET | /api/v1/digital-key/ops/requests/{request_id} | GetDigitalKeyOpsRequest | digital-key:read |
| POST | /api/v1/digital-key/ops/requests/{request_id}/decision | DecideDigitalKeyOpsRequest | digital-key:operate |
| GET | /api/v1/digital-key/ops/grants | ListDigitalKeyOpsGrants | digital-key:read |
| GET | /api/v1/digital-key/ops/grants/{grant_id} | GetDigitalKeyOpsGrant | digital-key:read |
| POST | /api/v1/digital-key/ops/grants/{grant_id}/revoke | RevokeDigitalKeyOpsGrant | digital-key:revoke |
| GET | /api/v1/digital-key/ops/audit-timeline | GetDigitalKeyOpsAuditTimeline | audit:read |
| GET | /api/v1/v2x/ops/candidates | ListV2XOpsCandidates | v2x:read |
| POST | /api/v1/v2x/ops/candidates | PostV2XOpsIngestCandidate | v2x:manage |
| GET | /api/v1/v2x/ops/candidates/{candidate_id} | GetV2XOpsCandidate | v2x:read |
| POST | /api/v1/v2x/ops/candidates/{candidate_id}/action | PostV2XOpsCandidateAction | v2x:manage |
| POST | /api/v1/v2x/ops/candidates/{candidate_id}/support | PostV2XOpsCandidateSupport | v2x:manage |
| GET | /api/v1/v2x/ops/events | ListV2XOpsEvents | v2x:read |
| GET | /api/v1/v2x/ops/reputation/{subject_id} | GetV2XOpsReputation | v2x:read |
| GET | /api/v1/governance/ops/reputation/{subject_id} | GetGovernanceReputation | governance:read |
| GET | /api/v1/governance/ops/reputation-events | ListGovernanceReputationEvents | governance:read |
| POST | /api/v1/governance/ops/reputation/{subject_id}/checkpoint | CreateGovernanceReputationCheckpoint | governance:write |
| POST | /api/v1/governance/ops/reputation/{subject_id}/event | ApplyGovernanceReputationEvent | governance:write |
| GET | /api/v1/governance/ops/reputation-checkpoints/{checkpoint_id} | GetGovernanceReputationCheckpoint | governance:read |
| GET | /api/v1/governance/ops/trust-events | ListTrustEvents | audit:read |

## D. /api/v2 (RM2-11, whole group JWT; SEC-01)
| METHOD | PATH | HANDLER | RBAC |
|---|---|---|---|
| POST | /api/v2/control/events | V2ControlEventIngress | identity:control |
| GET | /api/v2/control/subjects/{id} | V2GetControlSubject | identity:read |
| GET | /api/v2/subjects/{id}/governance | V2GetGovernance | governance:read |
| GET | /api/v2/subjects/{id}/capabilities | V2GetCapabilities | governance:read |
| GET | /api/v2/subjects/{id}/eligibility | V2GetEligibility | governance:read |
| GET | /api/v2/authorizations/{id} | V2GetAuthorization | governance:read |
| GET | /api/v2/operations/{operation_id} | V2GetOperation | governance:read |
| GET | /api/v2/operations/{operation_id}/audit-bundle | V2GetAuditBundle | audit:read |

## E. /console (CPDL product data, F1 facade — JWT + governance:read)
| METHOD | PATH | HANDLER | RBAC |
|---|---|---|---|
| GET | /console/vehicles | ConsoleListVehicles | governance:read |
| GET | /console/vehicles/{id} | ConsoleGetVehicle | governance:read |
| GET | /console/vehicles/{id}/activity | ConsoleVehicleActivity | governance:read |

NOTE: Frontend registry also lists PLANNED endpoints NOT in this router: /api/v1/ota/tasks, /api/v1/digital-key/grants|requests|decisions, /api/v1/v2x/events|decisions, /api/v1/logs/api-errors. Gateway domain routes (/api/v1/gateway/risks, digital-key/request, ota/install, evidence/events, signals/evaluate, context/*, ota/verify-install, v2x/evaluate) are NOT in cloud-api-go; they are served by gateway-cpp (C++) per repo-wide search.
