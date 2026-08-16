package handlers

import (
	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"database/sql"

	"aegisdrive/cloud-api-go/internal/application/auditunifiedsvc"
	"aegisdrive/cloud-api-go/internal/application/audstatussvc"
	"aegisdrive/cloud-api-go/internal/application/authsvc"
	"aegisdrive/cloud-api-go/internal/application/digitalkeyoffline"
	"aegisdrive/cloud-api-go/internal/application/digitalkeyopssvc"
	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/application/healthmatrixsvc"
	"aegisdrive/cloud-api-go/internal/application/keygrantsvc"
	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/application/opssvc"
	"aegisdrive/cloud-api-go/internal/application/otainstalltaskssvc"
	"aegisdrive/cloud-api-go/internal/application/otaprechecksvc"
	"aegisdrive/cloud-api-go/internal/application/otasvc"
	"aegisdrive/cloud-api-go/internal/application/reputationsvc"
	"aegisdrive/cloud-api-go/internal/application/v2xopssvc"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
	miniowrap "aegisdrive/cloud-api-go/internal/infrastructure/minio"
)

// Handlers holds all shared dependencies for HTTP handlers.
type Handlers struct {
	DB                  *sql.DB
	Config              *config.Config
	Storage             *miniowrap.Storage
	AuthService         *authsvc.AuthService
	OtaService          *otasvc.OtaService
	KeyGrantService     *keygrantsvc.KeyGrantService
	EvidenceService     *evidencesvc.EvidenceService
	ChainRegistry       *besu.Registry
	// DeploymentManifest is the loaded canonical chain/contract manifest
	// (nil when not configured). /chain/contracts and /runtime/info read it so
	// the API always serves the frozen canonical contract set.
	DeploymentManifest *besu.DeploymentManifest
	// MigrationState is the read-only schema migration snapshot captured at
	// startup (verify-only). /ready uses it to gate readiness on schema
	// integrity without performing any write.
	MigrationState *migrations.MigrationState
	OpsService          *opssvc.Service             // Entity Panorama aggregation
	AuditUnifiedService *auditunifiedsvc.Service    // Unified Audit timeline aggregation
	AudStatusService    *audstatussvc.Service       // AUD acceptance status + release gate
	HealthMatrixService *healthmatrixsvc.Service    // System health matrix aggregation
	OtaPrecheckService  *otaprechecksvc.Service     // OTA campaign precheck aggregation
	OtaInstallTaskSvc   *otainstalltaskssvc.Service // OTA install task lifecycle + ops-detail
	ReputationSvc       *reputationsvc.Service      // Business entity reputation (not Besu nodes)
	DigitalKeyOpsSvc    *digitalkeyopssvc.Service   // Digital Key request/grant lifecycle
	V2XOpsSvc           *v2xopssvc.Service          // V2X candidate/event/reputation ops
	OperationSvc        *operationssvc.Service      // P0-1 operations ledger
	AuthorizationHost   *authorityruntime.AuthorizationHost
	OTAPermitSigner     authorityruntime.OTAPermitSigner

	// OfflineDKResolveKey is the trusted device-key source for offline DK reconcile
	// (RM2-08H). It MUST NOT be a self-presented key. When nil, offline reconciliation
	// fails closed (every slot resolving a key -> INVALID_DEVICE_KEY_UNRESOLVED).
	// The expected field type (soft alias) -- cloud-api-go offline resolver signature.
	OfflineDKResolveKey digitalkeyoffline.KeyResolver
}

// NewHandlers creates a Handlers with the provided dependencies.
func NewHandlers(
	db *sql.DB,
	cfg *config.Config,
	storage *miniowrap.Storage,
	authSvc *authsvc.AuthService,
	otaSvc *otasvc.OtaService,
	keyGrantSvc *keygrantsvc.KeyGrantService,
	evidenceSvc *evidencesvc.EvidenceService,
	chainRegistry *besu.Registry,
	deploymentManifest *besu.DeploymentManifest,
	migrationState *migrations.MigrationState,
	opsSvc *opssvc.Service,
	auditUnifiedSvc *auditunifiedsvc.Service,
	audStatusSvc *audstatussvc.Service,
	healthMatrixSvc *healthmatrixsvc.Service,
	otaPrecheckSvc *otaprechecksvc.Service,
	otaInstallTaskSvc *otainstalltaskssvc.Service,
	reputationSvc *reputationsvc.Service,
	digitalKeyOpsSvc *digitalkeyopssvc.Service,
	v2xOpsSvc *v2xopssvc.Service,
	operationSvc *operationssvc.Service,
) *Handlers {
	return &Handlers{
		DB:                  db,
		Config:              cfg,
		Storage:             storage,
		AuthService:         authSvc,
		OtaService:          otaSvc,
		KeyGrantService:     keyGrantSvc,
		EvidenceService:     evidenceSvc,
		ChainRegistry:       chainRegistry,
		DeploymentManifest:  deploymentManifest,
		MigrationState:      migrationState,
		OpsService:          opsSvc,
		AuditUnifiedService: auditUnifiedSvc,
		AudStatusService:    audStatusSvc,
		HealthMatrixService: healthMatrixSvc,
		OtaPrecheckService:  otaPrecheckSvc,
		OtaInstallTaskSvc:   otaInstallTaskSvc,
		ReputationSvc:       reputationSvc,
		DigitalKeyOpsSvc:    digitalKeyOpsSvc,
		V2XOpsSvc:           v2xOpsSvc,
		OperationSvc:        operationSvc,
		AuthorizationHost:   authorityruntime.NewAuthorizationHost(authorityruntime.NewProductionRuntime(db)),
		OTAPermitSigner:     authorityruntime.MustPermitSigner(cfg.OTAPermitSignerPrivateKey),
	}
}
