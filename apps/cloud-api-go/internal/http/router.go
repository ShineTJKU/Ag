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
		r.Get("/gateways/{gateway_id}/profile", h.GetGatewayProfile)
		// Manifest is public release metadata (version, hashes, chunk list).
		// The C++ Gateway's gateway_api_routes.cpp handler fetches it without
		// a request signature to populate the manifest hint, which the OTA
		// runtime later verifies against its own signed manifest fetch.
		// Chunks and key-grant remain signature-protected.
		r.Get("/ota/releases/{release_id}/manifest", h.GetReleaseManifest)

		// Signature-protected gateway routes.
		r.Group(func(r chi.Router) {
			r.Use(middleware.GatewaySignature(h.DB))
			r.Post("/gateways/heartbeat", h.GatewayHeartbeat)
			r.Post("/evidence/events", h.PostEvidenceEvent)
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
			})

			// Reports routes
			r.Route("/reports", func(r chi.Router) {
				r.Get("/runs", h.ListTestRuns)
				r.Get("/latest", h.LatestReport)
				r.Get("/files/{filename}", h.GetReportFile)
			})
		})
	})

	return r
}
