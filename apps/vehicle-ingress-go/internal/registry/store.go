package registry

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strings"
)

var ErrGatewayNotFound = errors.New("gateway not found")

type GatewayRecord struct {
	GatewayID   string            `json:"gateway_id"`
	VehicleID   string            `json:"vehicle_id"`
	Status      string            `json:"status"`
	KeyStatus   string            `json:"key_status"`
	Revoked     bool              `json:"revoked"`
	AuthScopes  []string          `json:"auth_scopes"`
	HMACSecrets map[string]string `json:"hmac_secrets"`
}

// Active reports whether the gateway is operationally authorized to accept
// live ingress traffic.
//
// SECURITY: Only status == "ACTIVE" is accepted. This is the runtime
// authorization state, NOT the identity-proof state. trust_status == VERIFIED
// only proves the PoP signature validated during enrollment; it does NOT mean
// the on-chain binding receipt (tx_hash + block_number) has been written back.
// A gateway in PENDING_CHAIN / PENDING_RECEIPT / ANCHORING / BOUND must NOT
// be admitted to live traffic. See docs/protocols/runtime_status_contract.md
// Section 3.5.1 and docs/protocols/gateway_profile_identity_contract.md
// Section 8.1 for the normative definition.
func (g GatewayRecord) Active() bool {
	return strings.EqualFold(g.Status, "ACTIVE")
}

func (g GatewayRecord) IsRevoked() bool {
	return g.Revoked || strings.EqualFold(g.Status, "REVOKED") || strings.EqualFold(g.KeyStatus, "REVOKED")
}

func (g GatewayRecord) Allows(eventType string) bool {
	for _, scope := range g.AuthScopes {
		if scope == "*" || scope == eventType {
			return true
		}
	}
	return false
}

func (g GatewayRecord) Secret(keyVersion string) string {
	if g.HMACSecrets == nil {
		return ""
	}
	if keyVersion != "" {
		if secret := g.HMACSecrets[keyVersion]; secret != "" {
			return secret
		}
	}
	return g.HMACSecrets["default"]
}

type Store interface {
	LookupGateway(ctx context.Context, gatewayID string) (*GatewayRecord, error)
}

type StaticStore struct {
	gateways map[string]GatewayRecord
}

type staticRegistryFile struct {
	Gateways []GatewayRecord `json:"gateways"`
}

func LoadStaticStore(path, rawJSON string, defaultScopes []string, defaultSecret string) (*StaticStore, error) {
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		rawJSON = string(data)
	}
	var file staticRegistryFile
	if strings.TrimSpace(rawJSON) != "" {
		if err := json.Unmarshal([]byte(rawJSON), &file); err != nil {
			return nil, err
		}
	}
	store := &StaticStore{gateways: make(map[string]GatewayRecord)}
	for _, gw := range file.Gateways {
		normalizeRecord(&gw, defaultScopes, defaultSecret)
		store.gateways[gw.GatewayID] = gw
	}
	return store, nil
}

func (s *StaticStore) LookupGateway(_ context.Context, gatewayID string) (*GatewayRecord, error) {
	if s == nil {
		return nil, ErrGatewayNotFound
	}
	record, ok := s.gateways[gatewayID]
	if !ok {
		return nil, ErrGatewayNotFound
	}
	return &record, nil
}

type MySQLStore struct {
	db            *sql.DB
	defaultScopes []string
	defaultSecret string
}

func NewMySQLStore(db *sql.DB, defaultScopes []string, defaultSecret string) *MySQLStore {
	return &MySQLStore{db: db, defaultScopes: defaultScopes, defaultSecret: defaultSecret}
}

func (s *MySQLStore) LookupGateway(ctx context.Context, gatewayID string) (*GatewayRecord, error) {
	var record GatewayRecord
	var vehicleID, status, keyStatus sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(g.vehicle_id, ''), COALESCE(g.status, ''), COALESCE(gi.key_status, '')
		FROM gateways g
		LEFT JOIN gateway_identities gi ON gi.gateway_id = g.gateway_id
		WHERE g.gateway_id = ?
	`, gatewayID).Scan(&vehicleID, &status, &keyStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrGatewayNotFound
	}
	if err != nil {
		return nil, err
	}
	record.GatewayID = gatewayID
	record.VehicleID = vehicleID.String
	record.Status = status.String
	record.KeyStatus = keyStatus.String

	if record.VehicleID != "" {
		var bindingStatus sql.NullString
		err = s.db.QueryRowContext(ctx, `
			SELECT COALESCE(status, '')
			FROM vehicle_gateway_bindings
			WHERE vehicle_id = ? AND gateway_id = ?
			ORDER BY updated_at DESC, bound_at DESC, id DESC
			LIMIT 1
		`, record.VehicleID, gatewayID).Scan(&bindingStatus)
		if err == nil && bindingStatus.String != "" {
			record.Status = bindingStatus.String
		}
	}
	normalizeRecord(&record, s.defaultScopes, s.defaultSecret)
	return &record, nil
}

func normalizeRecord(record *GatewayRecord, defaultScopes []string, defaultSecret string) {
	record.Status = strings.ToUpper(record.Status)
	record.KeyStatus = strings.ToUpper(record.KeyStatus)
	if len(record.AuthScopes) == 0 {
		record.AuthScopes = append([]string(nil), defaultScopes...)
	}
	if record.HMACSecrets == nil {
		record.HMACSecrets = map[string]string{}
	}
	if record.HMACSecrets["default"] == "" && defaultSecret != "" {
		record.HMACSecrets["default"] = defaultSecret
	}
}
