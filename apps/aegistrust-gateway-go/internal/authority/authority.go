// Package authority implements the vehicle-side AuthorityPermit gate.
// Cloud remains the authority: this package only verifies, rechecks and
// consumes a short-lived permit.
package authority

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	protocol "aegisdrive/authorityprotocol"
	_ "modernc.org/sqlite"
)

var (
	ErrPermitReplay       = errors.New("authority: permit replay")
	ErrControlUnavailable = errors.New("authority: control state unavailable")
	ErrControlRejected    = errors.New("authority: control state rejected")
	ErrPermitBinding      = errors.New("authority: permit binding mismatch")
)

type ControlState struct {
	Status      string `json:"status"`
	KeyStateSeq int64  `json:"seq"`
	StateDigest string `json:"state_digest,omitempty"`
	VerifiedAt  string `json:"verified_at,omitempty"`
}

// ControlStateProvider is the KERI boundary. A provider must return the
// current state for the actor; missing/unavailable state is never interpreted
// as ACTIVE.
type ControlStateProvider interface {
	Resolve(ctx context.Context, aid string, expectedSeq int64) (ControlState, error)
}

// PermitRechecker supplies current binding/eligibility/capability facts at the
// Gateway edge. Implementations must return an error for stale or cloned
// bindings. It is intentionally an interface so the provider can be KERI/TEE
// backed without moving Cloud authority into the vehicle.
type PermitRechecker interface {
	Recheck(ctx context.Context, permit protocol.AuthorityPermit) error
}

type Verifier struct {
	db        *sql.DB
	signer    *ecdsa.PublicKey
	control   ControlStateProvider
	rechecker PermitRechecker
	now       func() time.Time
}

// New opens the Gateway's durable permit-consumption journal and parses the
// fixed Cloud signer trust anchor. An invalid anchor fails closed.
func New(ctx context.Context, databasePath, trustAnchorPEM string, control ControlStateProvider, rechecker PermitRechecker) (*Verifier, error) {
	if strings.TrimSpace(databasePath) == "" {
		return nil, errors.New("authority: database path is required")
	}
	pub, err := ParsePublicKeyPEM(trustAnchorPEM)
	if err != nil {
		return nil, fmt.Errorf("authority: trust anchor: %w", err)
	}
	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		return nil, fmt.Errorf("authority: open journal: %w", err)
	}
	if _, err := db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS authority_permit_consumptions (
 permit_id TEXT PRIMARY KEY,
 operation_id TEXT NOT NULL UNIQUE,
 consumed_at INTEGER NOT NULL
)`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("authority: migrate consumption journal: %w", err)
	}
	return &Verifier{db: db, signer: pub, control: control, rechecker: rechecker, now: time.Now}, nil
}

func NewWithDependencies(db *sql.DB, signer *ecdsa.PublicKey, control ControlStateProvider, rechecker PermitRechecker) (*Verifier, error) {
	if db == nil || signer == nil || signer.Curve != elliptic.P256() {
		return nil, errors.New("authority: P-256 signer and database are required")
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS authority_permit_consumptions (
 permit_id TEXT PRIMARY KEY, operation_id TEXT NOT NULL UNIQUE, consumed_at INTEGER NOT NULL)`); err != nil {
		return nil, fmt.Errorf("authority: migrate consumption journal: %w", err)
	}
	return &Verifier{db: db, signer: signer, control: control, rechecker: rechecker, now: time.Now}, nil
}

func (v *Verifier) Close() error {
	if v == nil || v.db == nil {
		return nil
	}
	return v.db.Close()
}

func (v *Verifier) SetClock(now func() time.Time) {
	if now != nil {
		v.now = now
	}
}

func ParsePublicKeyPEM(value string) (*ecdsa.PublicKey, error) {
	blk, _ := pem.Decode([]byte(value))
	if blk == nil {
		return nil, errors.New("public key PEM is required")
	}
	parsed, err := x509.ParsePKIXPublicKey(blk.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse PKIX key: %w", err)
	}
	pub, ok := parsed.(*ecdsa.PublicKey)
	if !ok || pub.Curve != elliptic.P256() {
		return nil, errors.New("ECDSA P-256 public key required")
	}
	return pub, nil
}

func (v *Verifier) Verify(ctx context.Context, env protocol.SignedOperationEnvelope, permit protocol.AuthorityPermit) error {
	if v == nil || v.signer == nil {
		return ErrControlUnavailable
	}
	if err := env.Validate(); err != nil {
		return fmt.Errorf("authority: envelope: %w", err)
	}
	now := time.Now()
	if v.now != nil {
		now = v.now()
	}
	if err := permit.Verify(v.signer, now); err != nil {
		return fmt.Errorf("authority: permit signature: %w", err)
	}
	if permit.OperationID != env.OperationID || permit.ActorIdentityID != env.ActorIdentityID ||
		permit.VehicleID != env.VehicleID || permit.GatewayID != env.GatewayID ||
		permit.Domain != env.BusinessDomain || permit.Action != env.Action || permit.ResourceID != env.ResourceID {
		return ErrPermitBinding
	}
	if permit.KeyStateSequence != env.KeyStateSequence || permit.CapabilityEpoch != env.CapabilityEpoch {
		return ErrPermitBinding
	}
	if permit.IssuedAt > env.IssuedAt || (env.ExpiresAt > 0 && permit.ExpiresAt < env.ExpiresAt) {
		return ErrPermitBinding
	}
	if permit.Decision != "" && permit.Decision != "ALLOW" && permit.Decision != "ALLOW_RESTRICTED" {
		return ErrPermitBinding
	}
	if v.control == nil {
		return ErrControlUnavailable
	}
	state, err := v.control.Resolve(ctx, permit.ActorIdentityID, permit.KeyStateSequence)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrControlUnavailable, err)
	}
	if state.Status != "ACTIVE" || state.KeyStateSeq != permit.KeyStateSequence {
		return fmt.Errorf("%w: status=%s seq=%d", ErrControlRejected, state.Status, state.KeyStateSeq)
	}
	if v.rechecker != nil {
		if err := v.rechecker.Recheck(ctx, permit); err != nil {
			return fmt.Errorf("%w: %v", ErrPermitBinding, err)
		}
	}
	return nil
}

func (v *Verifier) VerifyAndConsume(ctx context.Context, env protocol.SignedOperationEnvelope, permit protocol.AuthorityPermit) error {
	if err := v.Verify(ctx, env, permit); err != nil {
		return err
	}
	tx, err := v.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("authority: begin permit consumption: %w", err)
	}
	defer tx.Rollback()
	stamp := time.Now().Unix()
	if v.now != nil {
		stamp = v.now().Unix()
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO authority_permit_consumptions(permit_id,operation_id,consumed_at) VALUES(?,?,?)`, permit.PermitID, permit.OperationID, stamp); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "constraint") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return ErrPermitReplay
		}
		return fmt.Errorf("authority: consume permit: %w", err)
	}
	return tx.Commit()
}

// HTTPControlState calls the isolated KERI verifier service. Any non-2xx or
// malformed response is an unavailable/rejected authority, never ACTIVE.
type HTTPControlState struct {
	BaseURL string
	Client  *http.Client
}

func (h HTTPControlState) Resolve(ctx context.Context, aid string, _ int64) (ControlState, error) {
	base := strings.TrimRight(h.BaseURL, "/")
	if base == "" {
		return ControlState{}, ErrControlUnavailable
	}
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/aids/"+url.PathEscape(aid)+"/state", nil)
	if err != nil {
		return ControlState{}, fmt.Errorf("authority: control request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return ControlState{}, fmt.Errorf("authority: control request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ControlState{}, fmt.Errorf("authority: control status %d", resp.StatusCode)
	}
	var state ControlState
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		return ControlState{}, fmt.Errorf("authority: control response: %w", err)
	}
	if state.Status == "" {
		return ControlState{}, errors.New("authority: control response missing status")
	}
	return state, nil
}
