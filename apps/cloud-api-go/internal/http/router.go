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
	// RUNTIME-CONFIG-01 §43: /health = liveness; /ready = can safely serve
	// business traffic (schema verified, chain identity verified, deps up);
	// /runtime/info = self identity (build/config/chain/manifest/migration).
	r.Get("/health", h.HealthCheck)
	r.Get("/ready", h.GetReadiness)
	r.Get("/runtime/info", h.GetRuntimeInfo)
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
		// BACKEND-BUGFIX-WAVE-A A02 (OTA-F02): /ota/oem/release-proposals and
		// /ota/ecus/bind-target were previously registered HERE with NO
		// authentication (the handlers did not self-authenticate either), so
		// anonymous callers could create ECU bindings and release proposals.
		// They now live under the JWT+RBAC protected group (ota:manage).
		// /ota/ecus/execute-sim is a SIMULATED capability with no product
		// caller — it is REMOVED from the production router (the handler
		// remains for tests).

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
			// BACKEND-BUGFIX-WAVE-A A04 (GOV-AUTHZ-01): /auth/users exposes PII
			// (email/phone) and /auth/roles + /auth/permissions are RBAC
			// metadata — reads now require user:manage (was Auth-only).
			r.Get("/auth/roles", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.ListRoles)).ServeHTTP)
			r.Get("/auth/users", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.ListUsers)).ServeHTTP)
			r.Post("/auth/users", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.CreateUser)).ServeHTTP)
			r.Patch("/auth/users/{id}/status", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.UpdateUserStatus)).ServeHTTP)
			r.Delete("/auth/users/{id}", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.DeleteUser)).ServeHTTP)
			r.Get("/auth/permissions", middleware.RequirePermission("user:manage")(nethttp.HandlerFunc(h.ListPermissions)).ServeHTTP)

			// Vehicle routes
			r.Post("/vehicles/register", h.RegisterVehicle)
			// BACKEND-BUGFIX-WAVE-A A04 (GOV-AUTHZ-02): fleet reads were
			// Auth-only; they now require fleet:read.
			r.Get("/fleet/vehicles", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.ListVehicles)).ServeHTTP)
			r.Get("/fleet/gateways", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.ListGateways)).ServeHTTP)
			r.Get("/fleet/topology", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.FleetTopology)).ServeHTTP)
			r.Get("/fleet/live-status", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.FleetLiveStatus)).ServeHTTP)
			r.Get("/fleet/gateway-bindings", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.ListGatewayBindings)).ServeHTTP)
			r.Get("/fleet/status", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.FleetStatus)).ServeHTTP)
			r.Get("/fleet/ota-distribution", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.OTADistribution)).ServeHTTP)
			r.Get("/fleet/security-stream", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.SecurityStream)).ServeHTTP)
			r.Get("/gateways/{gateway_id}/runtime", middleware.RequirePermission("fleet:read")(nethttp.HandlerFunc(h.GetGatewayRuntime)).ServeHTTP)

			// Runtime matrix and release-candidate console pages.
			// BACKEND-BUGFIX-WAVE-A A04: governance:read.
			r.Get("/runtime/matrix", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.RuntimeMatrix)).ServeHTTP)
			r.Get("/v2x/candidates", middleware.RequirePermission("v2x:read")(nethttp.HandlerFunc(h.GetV2XCandidates)).ServeHTTP)
			r.Post("/v2x/candidates/clear", middleware.RequirePermission("v2x:manage")(nethttp.HandlerFunc(h.ClearV2XCandidates)).ServeHTTP)
			// P2-5: V2X entity reputation view (server-authoritative, NOT
			// blockchain node ratings). Exposes the v2x_reputation table.
			r.Get("/v2x/reputation", middleware.RequirePermission("v2x:read")(nethttp.HandlerFunc(h.ListV2XReputation)).ServeHTTP)
			r.Get("/digital-key/status", middleware.RequirePermission("digital-key:read")(nethttp.HandlerFunc(h.DigitalKeyStatus)).ServeHTTP)
			// BACKEND-BUGFIX-WAVE-A A04: governance:read.
			r.Get("/deployment/status", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.DeploymentStatus)).ServeHTTP)

			// P0-3: Digital Key authorizations are server-authoritative. The
			// Gateway digital-key/request handler consumes them via the gateway
			// profile snapshot; these endpoints let operators issue / revoke /
			// list authorizations without hand-editing SQL.
			// PRE-CPDL-RBAC-03: issue = digital-key:operate, revoke =
			// digital-key:revoke, list = digital-key:read.
			r.Post("/digital-key/authorizations", middleware.RequirePermission("digital-key:operate")(nethttp.HandlerFunc(h.CreateDigitalKeyAuthorization)).ServeHTTP)
			r.Get("/digital-key/authorizations", middleware.RequirePermission("digital-key:read")(nethttp.HandlerFunc(h.ListDigitalKeyAuthorizations)).ServeHTTP)
			r.Post("/digital-key/authorizations/{key_id}/revoke", middleware.RequirePermission("digital-key:revoke")(nethttp.HandlerFunc(h.RevokeDigitalKeyAuthorization)).ServeHTTP)
			r.Post("/digital-key/offline-lease/issue", middleware.RequirePermission("digital-key:operate")(nethttp.HandlerFunc(h.IssueOfflineDKLease)).ServeHTTP)
			r.Post("/digital-key/offline-lease/reconcile", middleware.RequirePermission("digital-key:operate")(nethttp.HandlerFunc(h.ReconcileOfflineDK)).ServeHTTP) // RM2-08H reconnect reconciliation HTTP surface

			// OTA protected routes (admin operations)
			r.Route("/ota/releases", func(r chi.Router) {
				r.Post("/upload", middleware.RequirePermission("ota:upload")(nethttp.HandlerFunc(h.UploadRelease)).ServeHTTP)
				r.Get("/", middleware.RequirePermission("ota:read")(nethttp.HandlerFunc(h.ListReleases)).ServeHTTP)
				r.Get("/{release_id}", middleware.RequirePermission("ota:read")(nethttp.HandlerFunc(h.GetRelease)).ServeHTTP)
				r.Get("/{release_id}/chunks", middleware.RequirePermission("ota:read")(nethttp.HandlerFunc(h.ListReleaseChunks)).ServeHTTP)
				r.Post("/{release_id}/publish", middleware.RequirePermission("ota:publish")(nethttp.HandlerFunc(h.PublishRelease)).ServeHTTP)
				r.Post("/{release_id}/revoke", middleware.RequirePermission("ota:revoke")(nethttp.HandlerFunc(h.RevokeRelease)).ServeHTTP)
				r.Post("/{release_id}/anchor", middleware.RequirePermission("ota:anchor")(nethttp.HandlerFunc(h.AnchorRelease)).ServeHTTP)
				r.Delete("/{release_id}", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.DeleteRelease)).ServeHTTP)
			})

			// OTA access grants & campaigns (outside /releases)
			// PRE-CPDL-RBAC-03: lifecycle writes = ota:manage, reads = ota:read.
			r.Post("/ota/suppliers", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.RegisterSupplier)).ServeHTTP)
			r.Post("/ota/oem/approvers", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.RegisterOEMApprover)).ServeHTTP)
			// BACKEND-BUGFIX-WAVE-A A02 (OTA-F02): release-proposals +
			// bind-target moved here (JWT + ota:manage). execute-sim is not
			// registered in the production router at all.
			r.Post("/ota/oem/release-proposals", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.RegisterReleaseProposal)).ServeHTTP)
			r.Post("/ota/ecus/bind-target", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.BindTargetECU)).ServeHTTP)
			r.Post("/ota/ecus", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.RegisterVehicleECU)).ServeHTTP)
			r.Post("/ota/permits/pre-state", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.RecordVehiclePreState)).ServeHTTP)
			r.Post("/ota/permits/issue", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.IssueOTAPermit)).ServeHTTP)
			r.Post("/ota/access-grants", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.CreateAccessGrant)).ServeHTTP)
			r.Get("/ota/campaigns", middleware.RequirePermission("ota:read")(nethttp.HandlerFunc(h.ListCampaigns)).ServeHTTP)
			r.Post("/ota/campaigns", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.CreateCampaign)).ServeHTTP)
			r.Get("/ota/campaigns/{campaignId}", middleware.RequirePermission("ota:read")(nethttp.HandlerFunc(h.GetCampaign)).ServeHTTP)
			r.Post("/ota/campaigns/{campaignId}/start", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.StartCampaign)).ServeHTTP)
			r.Post("/ota/campaigns/{campaignId}/pause", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.PauseCampaign)).ServeHTTP)
			r.Post("/ota/campaigns/{campaignId}/revoke", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.RevokeCampaign)).ServeHTTP)

			// Evidence routes (event creation is public for Gateway; read/admin are protected)
			// PRE-CPDL-RBAC-03: reads + verify-only = evidence:read, mutations = evidence:write.
			r.Route("/evidence", func(r chi.Router) {
				r.Get("/status", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.GetEvidenceStatus)).ServeHTTP)
				r.Get("/events", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.ListEvidenceEvents)).ServeHTTP)
				r.Get("/events/{evidence_id}", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.GetEvidenceEvent)).ServeHTTP)
				r.Get("/batches", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.ListEvidenceBatches)).ServeHTTP)
				r.Get("/pending", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.ListPendingEvidence)).ServeHTTP)
				r.Post("/verify-chain", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.VerifyEvidenceChain)).ServeHTTP)
				r.Post("/anchor", middleware.RequirePermission("evidence:write")(nethttp.HandlerFunc(h.AnchorEvidence)).ServeHTTP)
				r.Post("/batch-anchor", middleware.RequirePermission("evidence:write")(nethttp.HandlerFunc(h.BatchAnchor)).ServeHTTP)
				r.Post("/recover-pending", middleware.RequirePermission("evidence:write")(nethttp.HandlerFunc(h.RecoverPending)).ServeHTTP)
				r.Post("/tamper-check", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.TamperCheck)).ServeHTTP)

				// Merkle Tree batch integrity verification (Phase E3).
				// These close the off-chain root + per-event proof verification
				// loop for new batches, and report IsLegacy=true for old batches.
				r.Post("/batches/{batchId}/verify-integrity", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.VerifyBatchIntegrity)).ServeHTTP)
				r.Get("/batches/{batchId}/events/{evidenceId}/merkle-proof", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.GetMerkleProof)).ServeHTTP)
				r.Post("/batches/{batchId}/events/{evidenceId}/verify-proof", middleware.RequirePermission("evidence:read")(nethttp.HandlerFunc(h.VerifyEventProof)).ServeHTTP)
			})

			// Governance routes
			// PRE-CPDL-RBAC-03: reads = governance:read, identity reads =
			// identity:read, audit reads = audit:read, mutations = governance:write,
			// binding/authorization revoke = binding:revoke.
			r.Route("/governance", func(r chi.Router) {
				r.Get("/audit", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.ListAuditLogs)).ServeHTTP)
				r.Post("/audit", middleware.RequirePermission("governance:write")(nethttp.HandlerFunc(h.CreateAuditLog)).ServeHTTP)

				// Entities
				r.Get("/entities", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ListGovernanceEntities)).ServeHTTP)
				r.Post("/entities/register", middleware.RequirePermission("governance:write")(nethttp.HandlerFunc(h.RegisterEntity)).ServeHTTP)
				r.Post("/entities/{id}/revoke", middleware.RequirePermission("governance:write")(nethttp.HandlerFunc(h.RevokeEntity)).ServeHTTP)

				// Identities
				r.Get("/identities", middleware.RequirePermission("identity:read")(nethttp.HandlerFunc(h.ListIdentities)).ServeHTTP)
				r.Get("/identities/{entityId}", middleware.RequirePermission("identity:read")(nethttp.HandlerFunc(h.GetIdentity)).ServeHTTP)

				// Trusted nodes
				r.Get("/trusted-nodes", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ListTrustedNodes)).ServeHTTP)

				// Authorizations
				r.Get("/authorizations", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ListAuthorizations)).ServeHTTP)
				r.Get("/authorizations/expiring", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ListAuthorizationsExpiring)).ServeHTTP)
				r.Get("/authorizations/{grantId}", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.GetAuthorization)).ServeHTTP)
				r.Post("/authorizations/{id}/revoke", middleware.RequirePermission("binding:revoke")(nethttp.HandlerFunc(h.RevokeAuthorization)).ServeHTTP)

				// Revocations
				r.Get("/revocations", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ListRevocations)).ServeHTTP)

				// Trust view
				r.Get("/trust-view", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.GetTrustView)).ServeHTTP)

				// P2-5: TrustEvents audit table (migration up42). Exposes the
				// dedicated trust_events audit rows written by the V2X and
				// Digital Key workers. The Web Console must use this endpoint
				// for reputation-transition views rather than scraping
				// evidence_events.
				r.Get("/trust-events", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.ListTrustEvents)).ServeHTTP)
				r.Get("/trust-events/{subject_id}", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.GetTrustEventsBySubject)).ServeHTTP)

				// Publisher / Vehicle authorization
				r.Post("/publishers/authorize", middleware.RequirePermission("governance:write")(nethttp.HandlerFunc(h.AuthorizePublisher)).ServeHTTP)
				r.Post("/vehicles/authorize", middleware.RequirePermission("governance:write")(nethttp.HandlerFunc(h.AuthorizeVehicle)).ServeHTTP)
			})

			r.Route("/audit", func(r chi.Router) {
				r.Get("/user-operations", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.ListUserOperationAuditLogs)).ServeHTTP)
				// P0 backend aggregation: unified audit timeline. Replaces the
				// frontend's parallel scrape of operator-audit / evidence /
				// trust / governance APIs with a single backend-driven timeline.
				r.Get("/unified", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.GetUnifiedAudit)).ServeHTTP)
				// P0 backend aggregation: authoritative AUD-01..AUD-16 status +
				// release-gate summary. Frontend MUST NOT hardcode AUD status.
				r.Get("/aud-status", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.GetAudStatus)).ServeHTTP)
			})

			// ---- Operations console aggregation (P0) ----
			// Entity Panorama: single entity's state across OTA / Digital Key /
			// V2X / Evidence / Governance chains in one response. Replaces the
			// frontend's Promise.allSettled拼接 of fleet / digital-key / v2x /
			// evidence APIs.
			// BACKEND-BUGFIX-WAVE-A A04: governance:read.
			r.Get("/ops/entities/{entity_id}/panorama", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.GetEntityPanorama)).ServeHTTP)

			// ---- P0-1 operation ledger: GET /operations/{operation_id} ----
			// Returns the full REQUESTED..COMPLETED state machine + per-stage refs
			// (evidence / settlement / transition / audit bundle) for one operation_id.
			// BACKEND-BUGFIX-WAVE-A A04: governance:read.
			r.Get("/operations/{operation_id}", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.GetOperation)).ServeHTTP)

			// System Health Matrix: aggregates infrastructure (MySQL/MinIO/Besu),
			// fleet, evidence, chain, OTA, digital key, V2X, governance health.
			// Replaces the frontend's Promise.allSettled of 6+ APIs.
			// BACKEND-BUGFIX-WAVE-A A04: governance:read.
			r.Get("/system/ops/health-matrix", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.GetHealthMatrix)).ServeHTTP)

			// OTA campaign precheck: validates target readiness before a campaign
			// is created. Checks gateway_active / binding_active / profile_synced /
			// version_compatible. Checks requiring missing tables (ota_install_tasks,
			// simulator, storage) return NOT_CHECKED rather than fake PASS.
			// If campaign_id is supplied, results are persisted to
			// ota_install_tasks.precheck_result_json.
			r.Post("/ota/campaigns/precheck", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.PrecheckCampaign)).ServeHTTP)

			// OTA campaign ops-detail / tasks: real aggregation backed by the
			// ota_install_tasks table (migration up46). ANCHORED honesty enforced —
			// anchor_status=ANCHORED with empty tx_hash or block_number<=0 is
			// downgraded to PENDING_RECEIPT in the response.
			r.Get("/ota/campaigns/{campaignId}/ops-detail", middleware.RequirePermission("ota:read")(nethttp.HandlerFunc(h.GetCampaignOpsDetail)).ServeHTTP)
			r.Get("/ota/campaigns/{campaignId}/tasks", middleware.RequirePermission("ota:read")(nethttp.HandlerFunc(h.ListCampaignTasks)).ServeHTTP)

			// OTA campaign actions: START / PAUSE / RESUME / RETRY_FAILED / REVOKE /
			// CLOSE. REVOKE requires a reason. RETRY_FAILED only acts on
			// INSTALL_FAILED tasks. CLOSE requires all tasks to be terminal.
			// All actions write operator audit logs.
			r.Post("/ota/campaigns/{campaignId}/actions", middleware.RequirePermission("ota:manage")(nethttp.HandlerFunc(h.PostCampaignAction)).ServeHTTP)

			// ---- Digital Key ops (P0 — independent lifecycle, NOT parasitic on
			// ota_key_grants). Replaces the anti-pattern of trusting client-payload
			// authorization.status / revoked / valid_until / scopes. All
			// authorization facts are server-authoritative from DB. ANCHORED
			// honesty enforced in digitalkeyopssvc. ----
			r.Route("/digital-key/ops", func(r chi.Router) {
				r.Get("/requests", middleware.RequirePermission("digital-key:read")(nethttp.HandlerFunc(h.ListDigitalKeyOpsRequests)).ServeHTTP)
				r.Post("/requests", middleware.RequirePermission("digital-key:operate")(nethttp.HandlerFunc(h.CreateDigitalKeyOpsRequest)).ServeHTTP)
				r.Get("/requests/{request_id}", middleware.RequirePermission("digital-key:read")(nethttp.HandlerFunc(h.GetDigitalKeyOpsRequest)).ServeHTTP)
				r.Post("/requests/{request_id}/decision", middleware.RequirePermission("digital-key:operate")(nethttp.HandlerFunc(h.DecideDigitalKeyOpsRequest)).ServeHTTP)

				r.Get("/grants", middleware.RequirePermission("digital-key:read")(nethttp.HandlerFunc(h.ListDigitalKeyOpsGrants)).ServeHTTP)
				r.Get("/grants/{grant_id}", middleware.RequirePermission("digital-key:read")(nethttp.HandlerFunc(h.GetDigitalKeyOpsGrant)).ServeHTTP)
				r.Post("/grants/{grant_id}/revoke", middleware.RequirePermission("digital-key:revoke")(nethttp.HandlerFunc(h.RevokeDigitalKeyOpsGrant)).ServeHTTP)

				r.Get("/audit-timeline", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.GetDigitalKeyOpsAuditTimeline)).ServeHTTP)
			})

			// ---- V2X ops (P0 — candidate / support / decision / reputation /
			// evidence state machine). Replaces the candidate-pool display with a
			// durable state machine. Does NOT expose blockchain node ratings —
			// only V2X business entity reputation. ANCHORED honesty enforced in
			// v2xopssvc. ----
			r.Route("/v2x/ops", func(r chi.Router) {
				r.Get("/candidates", middleware.RequirePermission("v2x:read")(nethttp.HandlerFunc(h.ListV2XOpsCandidates)).ServeHTTP)
				r.Post("/candidates", middleware.RequirePermission("v2x:manage")(nethttp.HandlerFunc(h.PostV2XOpsIngestCandidate)).ServeHTTP)
				r.Get("/candidates/{candidate_id}", middleware.RequirePermission("v2x:read")(nethttp.HandlerFunc(h.GetV2XOpsCandidate)).ServeHTTP)
				r.Post("/candidates/{candidate_id}/action", middleware.RequirePermission("v2x:manage")(nethttp.HandlerFunc(h.PostV2XOpsCandidateAction)).ServeHTTP)
				r.Post("/candidates/{candidate_id}/support", middleware.RequirePermission("v2x:manage")(nethttp.HandlerFunc(h.PostV2XOpsCandidateSupport)).ServeHTTP)

				r.Get("/events", middleware.RequirePermission("v2x:read")(nethttp.HandlerFunc(h.ListV2XOpsEvents)).ServeHTTP)
				r.Get("/reputation/{subject_id}", middleware.RequirePermission("v2x:read")(nethttp.HandlerFunc(h.GetV2XOpsReputation)).ServeHTTP)
			})

			// ---- Governance reputation ops (P0 — unified business-entity
			// reputation model for vehicle / gateway / publisher / v2x source /
			// device / operator). Distinct from Besu trusted-node consensus
			// reputation (exposed via /governance/trusted-nodes). ANCHORED honesty
			// enforced in reputationsvc. chain_checkpoint_status=NOT_CONFIGURED —
			// no contract support yet; API never fabricates ANCHORED. ----
			r.Route("/governance/ops", func(r chi.Router) {
				r.Get("/reputation/{subject_id}", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.GetGovernanceReputation)).ServeHTTP)
				r.Get("/reputation-events", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ListGovernanceReputationEvents)).ServeHTTP)
				r.Post("/reputation/{subject_id}/checkpoint", middleware.RequirePermission("governance:write")(nethttp.HandlerFunc(h.CreateGovernanceReputationCheckpoint)).ServeHTTP)
				r.Post("/reputation/{subject_id}/event", middleware.RequirePermission("governance:write")(nethttp.HandlerFunc(h.ApplyGovernanceReputationEvent)).ServeHTTP)
				r.Get("/reputation-checkpoints/{checkpoint_id}", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.GetGovernanceReputationCheckpoint)).ServeHTTP)
				// Alias of /governance/trust-events at the /ops/ path for the
				// aggregation-driven frontend.
				r.Get("/trust-events", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.ListTrustEvents)).ServeHTTP)
			})

			// Reports routes
			// BACKEND-BUGFIX-WAVE-A A04 (GOV-AUTHZ-02): reports are audit/test
			// outputs — reads now require audit:read (was Auth-only).
			r.Route("/reports", func(r chi.Router) {
				r.Get("/runs", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.ListTestRuns)).ServeHTTP)
				r.Get("/latest", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.LatestReport)).ServeHTTP)
				r.Get("/files/{filename}", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.GetReportFile)).ServeHTTP)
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
				r.Get("/{id}", middleware.RequirePermission("identity:read")(nethttp.HandlerFunc(h.V2GetControlSubject)).ServeHTTP)
			})
		})
		r.Route("/subjects", func(r chi.Router) {
			r.Get("/{id}/governance", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.V2GetGovernance)).ServeHTTP)
			r.Get("/{id}/capabilities", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.V2GetCapabilities)).ServeHTTP)
			r.Get("/{id}/eligibility", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.V2GetEligibility)).ServeHTTP)
		})
		r.Route("/authorizations", func(r chi.Router) {
			r.Get("/{id}", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.V2GetAuthorization)).ServeHTTP)
		})
		r.Route("/operations", func(r chi.Router) {
			r.Get("/{operation_id}", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.V2GetOperation)).ServeHTTP)
			r.Get("/{operation_id}/audit-bundle", middleware.RequirePermission("audit:read")(nethttp.HandlerFunc(h.V2GetAuditBundle)).ServeHTTP)
		})
	})

	// CPDL /console/* product-data namespace (E2/E3 + F1 facade): the Cloud
	// Console reads ONLY these endpoints — never the domain API surface.
	r.Route("/console", func(r chi.Router) {
		r.Use(middleware.Auth(h.Config.JWTSecret))
		r.Get("/vehicles", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ConsoleListVehicles)).ServeHTTP)
		r.Get("/vehicles/{id}", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ConsoleGetVehicle)).ServeHTTP)
		r.Get("/vehicles/{id}/activity", middleware.RequirePermission("governance:read")(nethttp.HandlerFunc(h.ConsoleVehicleActivity)).ServeHTTP)
	})

	return r
}
