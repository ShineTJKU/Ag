package http

import (
	nethttp "net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"aegisdrive/cloud-api-go/internal/http/handlers"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	"aegisdrive/cloud-api-go/internal/infrastructure/outbox"
)

// NewRouter creates a chi router with all middleware and route groups
// registered, wired to the supplied Handlers.
func NewRouter(h *handlers.Handlers, chainRegistry *besu.Registry, outboxWorker *outbox.Worker) chi.Router {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.CORS)
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logging)
	r.Use(chimiddleware.Recoverer)

	// Health check (no auth)
	r.Get("/health", h.HealthCheck)
	r.Get("/health/governance", handlers.GovernanceHealth(chainRegistry, outboxWorker))

	// API v1 group
	r.Route("/api/v1", func(r chi.Router) {
		// ---- System routes (no auth) ----
		r.Get("/system/health", h.SystemHealth)
		r.Get("/database/status", h.DatabaseStatus)
		r.Get("/storage/status", h.StorageStatus)
		r.Get("/chain/status", h.ChainStatus)
		r.Get("/chain/contracts", h.GetChainContracts)
		r.Get("/chain/block/latest", h.GetChainBlockLatest)
		r.Get("/chain/tx/{txHash}", h.GetChainTx)
		r.Get("/chain/peers", h.GetChainPeers)
		r.Get("/chain/metrics/summary", h.GetChainMetricsSummary)
		r.Get("/system/topology", h.SystemTopology)

		// ---- Besu (blockchain client) routes ----
		r.Route("/besu", func(r chi.Router) {
			r.Get("/client-version", h.GetBesuClientVersion)
			r.Get("/network", h.GetBesuNetwork)
			r.Get("/block/latest", h.GetBesuBlockLatest)
			r.Get("/peers", h.GetBesuPeers)
			r.Get("/validators", h.GetBesuValidators)
			r.Get("/pending-votes", h.GetBesuPendingVotes)
			r.Get("/permissioning/nodes", h.GetBesuPermissioningNodes)
			r.Get("/permissioning/accounts", h.GetBesuPermissioningAccounts)
			r.Get("/metrics/summary", h.GetBesuMetricsSummary)
			r.Post("/permissioning/nodes/propose-add", h.PostBesuPermissioningNodesProposeAdd)
			r.Post("/permissioning/nodes/propose-remove", h.PostBesuPermissioningNodesProposeRemove)
		})

		// ---- Gateway-accessible routes (no JWT required) ----
		// These are called by C++ Gateway during OTA install; each handler
		// performs its own authentication/authorization checks.
		// Enrollment uses proof-of-possession (verified inside the handler)
		// so it is NOT wrapped by the GatewaySignature middleware; all other
		// gateway-facing routes below require a valid request signature.
		r.Post("/gateways/enroll", h.EnrollGateway)
		r.Group(func(r chi.Router) {
			r.Use(middleware.OptionalGatewaySignature(h.DB))
			r.Get("/gateways/{gateway_id}/profile", h.GetGatewayProfile)
		})
		// Manifest is public release metadata (version, hashes, chunk list).
		// The C++ Gateway's gateway_api_routes.cpp handler fetches it without
		// a request signature to populate the manifest hint, which the OTA
		// runtime later verifies against its own signed manifest fetch.
		// Chunks and key-grant remain signature-protected.
		r.Get("/ota/releases/{release_id}/manifest", h.GetReleaseManifest)
		r.Post("/ota/suppliers/precheck-proposal", h.PrecheckSupplierProposal)
		r.Post("/ota/oem/approve", h.ApplyOEMApproval)
		r.Post("/ota/oem/release-proposals", h.RegisterReleaseProposal)
		r.Post("/ota/ecus/bind-target", h.BindTargetECU)
		r.Post("/ota/ecus/execute-sim", h.ExecuteSimulatedInstall)

		// Signature-protected gateway routes.
		r.Group(func(r chi.Router) {
			r.Use(middleware.GatewaySignature(h.DB))
			r.Post("/gateways/heartbeat", h.GatewayHeartbeat)
			r.Post("/evidence/events", h.PostEvidenceEvent)
			r.Post("/gateway/execution-result", h.PostExecutionResult)
			r.Post("/ota/releases/{release_id}/key-grant", h.KeyGrant)
			r.Get("/ota/releases/{release_id}/chunks/{index}", h.GetReleaseChunk)
		})

		// ---- Public auth routes ----
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", h.Login)
		})

		// ---- Protected routes ----
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(h.Config.JWTSecret))

			// Auth protected routes
			r.Post("/auth/logout", h.Logout)
			r.Get("/auth/me", h.Me)
			r.Get("/auth/roles", h.ListRoles)
			r.Get("/auth/users", h.ListUsers)
			r.Post("/auth/users", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.CreateUser)).ServeHTTP)
			r.Patch("/auth/users/{id}/status", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.UpdateUserStatus)).ServeHTTP)
			r.Delete("/auth/users/{id}", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.DeleteUser)).ServeHTTP)
			r.Get("/auth/permissions", h.ListPermissions)

			// Vehicle routes
			r.Post("/vehicles/register", h.RegisterVehicle)
			r.Get("/fleet/vehicles", h.ListVehicles)
			r.Get("/fleet/gateways", h.ListGateways)
			r.Get("/fleet/topology", h.FleetTopology)
			r.Get("/fleet/live-status", h.FleetLiveStatus)
			r.Get("/fleet/gateway-bindings", h.ListGatewayBindings)
			r.Get("/fleet/status", h.FleetStatus)
			r.Get("/fleet/ota-distribution", h.OTADistribution)
			r.Get("/fleet/security-stream", h.SecurityStream)
			r.Get("/gateways/{gateway_id}/runtime", h.GetGatewayRuntime)

			// Runtime matrix and release-candidate console pages.
			r.Get("/runtime/matrix", h.RuntimeMatrix)
			r.Get("/v2x/candidates", h.GetV2XCandidates)
			r.Post("/v2x/candidates/clear", h.ClearV2XCandidates)
			// P2-5: V2X entity reputation view (server-authoritative, NOT
			// blockchain node ratings). Exposes the v2x_reputation table.
			r.Get("/v2x/reputation", h.ListV2XReputation)
			r.Get("/digital-key/status", h.DigitalKeyStatus)
			r.Get("/deployment/status", h.DeploymentStatus)

			// P0-3: Digital Key authorizations are server-authoritative. The
			// Gateway digital-key/request handler consumes them via the gateway
			// profile snapshot; these endpoints let operators issue / revoke /
			// list authorizations without hand-editing SQL.
			r.Post("/digital-key/authorizations", h.CreateDigitalKeyAuthorization)
			r.Get("/digital-key/authorizations", h.ListDigitalKeyAuthorizations)
			r.Post("/digital-key/authorizations/{key_id}/revoke", h.RevokeDigitalKeyAuthorization)
			r.Post("/digital-key/offline-lease/issue", h.IssueOfflineDKLease)
			r.Post("/digital-key/offline-lease/reconcile", h.ReconcileOfflineDK) // RM2-08H reconnect reconciliation HTTP surface

			// OTA protected routes (admin operations)
			r.Route("/ota/releases", func(r chi.Router) {
				r.Post("/upload", h.UploadRelease)
				r.Get("/", h.ListReleases)
				r.Get("/{release_id}", h.GetRelease)
				r.Get("/{release_id}/chunks", h.ListReleaseChunks)
				r.Post("/{release_id}/publish", middleware.RequirePermission("ota:publish")(nethttp.HandlerFunc(h.PublishRelease)).ServeHTTP)
				r.Post("/{release_id}/revoke", middleware.RequirePermission("ota:revoke")(nethttp.HandlerFunc(h.RevokeRelease)).ServeHTTP)
				r.Post("/{release_id}/anchor", middleware.RequirePermission("ota:anchor")(nethttp.HandlerFunc(h.AnchorRelease)).ServeHTTP)
				r.Delete("/{release_id}", h.DeleteRelease)
			})

			// OTA access grants & campaigns (outside /releases)
			r.Post("/ota/suppliers", h.RegisterSupplier)
			r.Post("/ota/oem/approvers", h.RegisterOEMApprover)
			r.Post("/ota/ecus", h.RegisterVehicleECU)
			r.Post("/ota/permits/pre-state", h.RecordVehiclePreState)
			r.Post("/ota/permits/issue", h.IssueOTAPermit)
			r.Post("/ota/access-grants", h.CreateAccessGrant)
			r.Get("/ota/campaigns", h.ListCampaigns)
			r.Post("/ota/campaigns", h.CreateCampaign)
			r.Get("/ota/campaigns/{campaignId}", h.GetCampaign)
			r.Post("/ota/campaigns/{campaignId}/start", h.StartCampaign)
			r.Post("/ota/campaigns/{campaignId}/pause", h.PauseCampaign)
			r.Post("/ota/campaigns/{campaignId}/revoke", h.RevokeCampaign)

			// Evidence routes (event creation is public for Gateway; read/admin are protected)
			r.Route("/evidence", func(r chi.Router) {
				r.Get("/status", h.GetEvidenceStatus)
				r.Get("/events", h.ListEvidenceEvents)
				r.Get("/events/{evidence_id}", h.GetEvidenceEvent)
				r.Get("/batches", h.ListEvidenceBatches)
				r.Get("/pending", h.ListPendingEvidence)
				r.Post("/verify-chain", h.VerifyEvidenceChain)
				r.Post("/anchor", h.AnchorEvidence)
				r.Post("/batch-anchor", h.BatchAnchor)
				r.Post("/recover-pending", h.RecoverPending)
				r.Post("/tamper-check", h.TamperCheck)

				// Merkle Tree batch integrity verification (Phase E3).
				// These close the off-chain root + per-event proof verification
				// loop for new batches, and report IsLegacy=true for old batches.
				r.Post("/batches/{batchId}/verify-integrity", h.VerifyBatchIntegrity)
				r.Get("/batches/{batchId}/events/{evidenceId}/merkle-proof", h.GetMerkleProof)
				r.Post("/batches/{batchId}/events/{evidenceId}/verify-proof", h.VerifyEventProof)
			})

			// Governance routes
			r.Route("/governance", func(r chi.Router) {
				r.Get("/audit", h.ListAuditLogs)
				r.Post("/audit", h.CreateAuditLog)

				// Entities
				r.Get("/entities", h.ListGovernanceEntities)
				r.Post("/entities/register", h.RegisterEntity)
				r.Post("/entities/{id}/revoke", h.RevokeEntity)

				// Identities
				r.Get("/identities", h.ListIdentities)
				r.Get("/identities/{entityId}", h.GetIdentity)

				// Trusted nodes
				r.Get("/trusted-nodes", h.ListTrustedNodes)

				// Authorizations
				r.Get("/authorizations", h.ListAuthorizations)
				r.Get("/authorizations/expiring", h.ListAuthorizationsExpiring)
				r.Get("/authorizations/{grantId}", h.GetAuthorization)
				r.Post("/authorizations/{id}/revoke", h.RevokeAuthorization)

				// Revocations
				r.Get("/revocations", h.ListRevocations)

				// Trust view
				r.Get("/trust-view", h.GetTrustView)

				// P2-5: TrustEvents audit table (migration up42). Exposes the
				// dedicated trust_events audit rows written by the V2X and
				// Digital Key workers. The Web Console must use this endpoint
				// for reputation-transition views rather than scraping
				// evidence_events.
				r.Get("/trust-events", h.ListTrustEvents)
				r.Get("/trust-events/{subject_id}", h.GetTrustEventsBySubject)

				// Publisher / Vehicle authorization
				r.Post("/publishers/authorize", h.AuthorizePublisher)
				r.Post("/vehicles/authorize", h.AuthorizeVehicle)
			})

			r.Route("/audit", func(r chi.Router) {
				r.Get("/user-operations", h.ListUserOperationAuditLogs)
				// P0 backend aggregation: unified audit timeline. Replaces the
				// frontend's parallel scrape of operator-audit / evidence /
				// trust / governance APIs with a single backend-driven timeline.
				r.Get("/unified", h.GetUnifiedAudit)
				// P0 backend aggregation: authoritative AUD-01..AUD-16 status +
				// release-gate summary. Frontend MUST NOT hardcode AUD status.
				r.Get("/aud-status", h.GetAudStatus)
			})

			// ---- Operations console aggregation (P0) ----
			// Entity Panorama: single entity's state across OTA / Digital Key /
			// V2X / Evidence / Governance chains in one response. Replaces the
			// frontend's Promise.allSettled拼接 of fleet / digital-key / v2x /
			// evidence APIs.
			r.Get("/ops/entities/{entity_id}/panorama", h.GetEntityPanorama)

			// ---- P0-1 operation ledger: GET /operations/{operation_id} ----
			// Returns the full REQUESTED..COMPLETED state machine + per-stage refs
			// (evidence / settlement / transition / audit bundle) for one operation_id.
			r.Get("/operations/{operation_id}", h.GetOperation)

			// System Health Matrix: aggregates infrastructure (MySQL/MinIO/Besu),
			// fleet, evidence, chain, OTA, digital key, V2X, governance health.
			// Replaces the frontend's Promise.allSettled of 6+ APIs.
			r.Get("/system/ops/health-matrix", h.GetHealthMatrix)

			// OTA campaign precheck: validates target readiness before a campaign
			// is created. Checks gateway_active / binding_active / profile_synced /
			// version_compatible. Checks requiring missing tables (ota_install_tasks,
			// simulator, storage) return NOT_CHECKED rather than fake PASS.
			// If campaign_id is supplied, results are persisted to
			// ota_install_tasks.precheck_result_json.
			r.Post("/ota/campaigns/precheck", h.PrecheckCampaign)

			// OTA campaign ops-detail / tasks: real aggregation backed by the
			// ota_install_tasks table (migration up46). ANCHORED honesty enforced —
			// anchor_status=ANCHORED with empty tx_hash or block_number<=0 is
			// downgraded to PENDING_RECEIPT in the response.
			r.Get("/ota/campaigns/{campaignId}/ops-detail", h.GetCampaignOpsDetail)
			r.Get("/ota/campaigns/{campaignId}/tasks", h.ListCampaignTasks)

			// OTA campaign actions: START / PAUSE / RESUME / RETRY_FAILED / REVOKE /
			// CLOSE. REVOKE requires a reason. RETRY_FAILED only acts on
			// INSTALL_FAILED tasks. CLOSE requires all tasks to be terminal.
			// All actions write operator audit logs.
			r.Post("/ota/campaigns/{campaignId}/actions", h.PostCampaignAction)

			// ---- Digital Key ops (P0 — independent lifecycle, NOT parasitic on
			// ota_key_grants). Replaces the anti-pattern of trusting client-payload
			// authorization.status / revoked / valid_until / scopes. All
			// authorization facts are server-authoritative from DB. ANCHORED
			// honesty enforced in digitalkeyopssvc. ----
			r.Route("/digital-key/ops", func(r chi.Router) {
				r.Get("/requests", h.ListDigitalKeyOpsRequests)
				r.Post("/requests", h.CreateDigitalKeyOpsRequest)
				r.Get("/requests/{request_id}", h.GetDigitalKeyOpsRequest)
				r.Post("/requests/{request_id}/decision", h.DecideDigitalKeyOpsRequest)

				r.Get("/grants", h.ListDigitalKeyOpsGrants)
				r.Get("/grants/{grant_id}", h.GetDigitalKeyOpsGrant)
				r.Post("/grants/{grant_id}/revoke", h.RevokeDigitalKeyOpsGrant)

				r.Get("/audit-timeline", h.GetDigitalKeyOpsAuditTimeline)
			})

			// ---- V2X ops (P0 — candidate / support / decision / reputation /
			// evidence state machine). Replaces the candidate-pool display with a
			// durable state machine. Does NOT expose blockchain node ratings —
			// only V2X business entity reputation. ANCHORED honesty enforced in
			// v2xopssvc. ----
			r.Route("/v2x/ops", func(r chi.Router) {
				r.Get("/candidates", h.ListV2XOpsCandidates)
				r.Post("/candidates", h.PostV2XOpsIngestCandidate)
				r.Get("/candidates/{candidate_id}", h.GetV2XOpsCandidate)
				r.Post("/candidates/{candidate_id}/action", h.PostV2XOpsCandidateAction)
				r.Post("/candidates/{candidate_id}/support", h.PostV2XOpsCandidateSupport)

				r.Get("/events", h.ListV2XOpsEvents)
				r.Get("/reputation/{subject_id}", h.GetV2XOpsReputation)
			})

			// ---- Governance reputation ops (P0 — unified business-entity
			// reputation model for vehicle / gateway / publisher / v2x source /
			// device / operator). Distinct from Besu trusted-node consensus
			// reputation (exposed via /governance/trusted-nodes). ANCHORED honesty
			// enforced in reputationsvc. chain_checkpoint_status=NOT_CONFIGURED —
			// no contract support yet; API never fabricates ANCHORED. ----
			r.Route("/governance/ops", func(r chi.Router) {
				r.Get("/reputation/{subject_id}", h.GetGovernanceReputation)
				r.Get("/reputation-events", h.ListGovernanceReputationEvents)
				r.Post("/reputation/{subject_id}/checkpoint", h.CreateGovernanceReputationCheckpoint)
				r.Post("/reputation/{subject_id}/event", h.ApplyGovernanceReputationEvent)
				r.Get("/reputation-checkpoints/{checkpoint_id}", h.GetGovernanceReputationCheckpoint)
				// Alias of /governance/trust-events at the /ops/ path for the
				// aggregation-driven frontend.
				r.Get("/trust-events", h.ListTrustEvents)
			})

			// Reports routes
			r.Route("/reports", func(r chi.Router) {
				r.Get("/runs", h.ListTestRuns)
				r.Get("/latest", h.LatestReport)
				r.Get("/files/{filename}", h.GetReportFile)
			})
		})
	})

	// ---- API v2 (RM2-11) ----
	// RM2_P2_SCOPE_DECISIONS §N core subset: control / governance /
	// authorizations / operations (+ AuditBundle). These are read-model
	// queries over the governance_subject_projection materialisation; they do
	// NOT duplicate the full /api/v1 surface. Control-event ingress is exposed
	// here (necessary control-event ingress per §8).
	//
	// SECURITY BOUNDARY (PRE-CPDL-SEC-01): the whole /api/v2 group requires
	// JWT authentication (PRE-CPDL Phase-1 audit: the group was previously
	// registered OUTSIDE middleware.Auth, so every read endpoint and even
	// POST /control/events were anonymously reachable). Reads now require a
	// valid session; control-event ingress additionally requires the
	// identity:control permission so an arbitrary logged-in user cannot
	// submit KERI control events.
	r.Route("/api/v2", func(r chi.Router) {
		r.Use(middleware.Auth(h.Config.JWTSecret))
		r.Route("/control", func(r chi.Router) {
			r.Post("/events", middleware.RequirePermission("identity:control")(nethttp.HandlerFunc(h.V2ControlEventIngress)).ServeHTTP)
			r.Route("/subjects", func(r chi.Router) {
				r.Get("/{id}", h.V2GetControlSubject)
			})
		})
		r.Route("/subjects", func(r chi.Router) {
			r.Get("/{id}/governance", h.V2GetGovernance)
			r.Get("/{id}/capabilities", h.V2GetCapabilities)
			r.Get("/{id}/eligibility", h.V2GetEligibility)
		})
		r.Route("/authorizations", func(r chi.Router) {
			r.Get("/{id}", h.V2GetAuthorization)
		})
		r.Route("/operations", func(r chi.Router) {
			r.Get("/{operation_id}", h.V2GetOperation)
			r.Get("/{operation_id}/audit-bundle", h.V2GetAuditBundle)
		})
	})

	return r
}
