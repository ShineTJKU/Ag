package handlers

import (
	"database/sql"

	"aegisdrive/cloud-api-go/internal/application/authsvc"
	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/application/keygrantsvc"
	"aegisdrive/cloud-api-go/internal/application/otasvc"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	miniowrap "aegisdrive/cloud-api-go/internal/infrastructure/minio"
)

// Handlers holds all shared dependencies for HTTP handlers.
type Handlers struct {
	DB              *sql.DB
	Config          *config.Config
	Storage         *miniowrap.Storage
	AuthService     *authsvc.AuthService
	OtaService      *otasvc.OtaService
	KeyGrantService *keygrantsvc.KeyGrantService
	EvidenceService *evidencesvc.EvidenceService
	ChainRegistry   *besu.Registry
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
) *Handlers {
	return &Handlers{
		DB:              db,
		Config:          cfg,
		Storage:         storage,
		AuthService:     authSvc,
		OtaService:      otaSvc,
		KeyGrantService: keyGrantSvc,
		EvidenceService: evidenceSvc,
		ChainRegistry:   chainRegistry,
	}
}
