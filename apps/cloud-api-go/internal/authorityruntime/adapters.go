package authorityruntime

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"fmt"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/authorization"
)

// ---------------------------------------------------------------
// Production adapters. identity + binding wire to existing tables; the
// later-domain authorities (eligibility/capability/risk/trust/control) are
// declared as fail-closed NotWired adapters in notwired.go resolving to
// BLOCKED + DEPENDENCY_UNAVAILABLE until their owning work packages
// (RM2-01/02/03/05/06) land a real adapter. Degenerating these to ALLOW is
// FORBIDDEN — an unwired authority can never yield a fabricated positive.
// ---------------------------------------------------------------

// SQLIdentityAdapter reads gateway_identities.key_status as the identity
// authority (RM2-00B §1 Identity = governance authority; existing table).
// A missing row or a non-ACTIVE key_status resolves to StatusRevoked
// (fail-closed), never an implicit ACTIVE.
type SQLIdentityAdapter struct {
	DB *sql.DB
}

func (a *SQLIdentityAdapter) Snapshot(ctx context.Context, identityID string) (Status, error) {
	var keyStatus string
	err := a.DB.QueryRowContext(ctx,
		`SELECT key_status FROM gateway_identities WHERE gateway_id = ?`, identityID).Scan(&keyStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return StatusRevoked, nil
	}
	if err != nil {
		return StatusUnavailable, err
	}
	switch keyStatus {
	case "ACTIVE":
		return StatusActive, nil
	case "ROTATING":
		return StatusRotating, nil
	default:
		return StatusRevoked, nil
	}
}

// SQLBindingAdapter reads vehicle_gateway_bindings (vehicle_id, gateway_id).
// RM2-00B §1 Binding = governance authority; existence of the row is the
// bound fact. A missing row → no required binding → ResolveRequiredBindings
// returns an empty set so the runtime DENYs with BINDING_INVALID.
type SQLBindingAdapter struct {
	DB *sql.DB
}

func (a *SQLBindingAdapter) ResolveRequiredBindings(ctx context.Context, vehicleID, gatewayID string) ([]BindingRef, error) {
	var bindID string
	err := a.DB.QueryRowContext(ctx,
		`SELECT CONCAT(vehicle_id, ':', gateway_id) FROM vehicle_gateway_bindings
		 WHERE vehicle_id = ? AND gateway_id = ?`, vehicleID, gatewayID).Scan(&bindID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []BindingRef{{BindingID: bindID, Version: 1, Status: StatusActive}}, nil
}

// CanonicalVerifier authenticates a SignedOperationEnvelope against the
// actor's public key (gateway_identities.public_key_pem) using the canonical
// ECDSA P-256 low-S verifier (single source, packages/canonical). It
// re-derives the signing base from the envelope so tampering anywhere in the
// signed field set invalidates the signature (V-CANON-002).
type CanonicalVerifier struct {
	DB *sql.DB
}

func (v *CanonicalVerifier) VerifyAuthenticated(ctx context.Context, actorKeyID string, env *canonical.SignedOperationEnvelope) (bool, authorization.ReasonCode, error) {
	var pubPEM string
	err := v.DB.QueryRowContext(ctx,
		`SELECT COALESCE(public_key_pem, '') FROM gateway_identities WHERE gateway_id = ?`, actorKeyID).Scan(&pubPEM)
	if errors.Is(err, sql.ErrNoRows) || pubPEM == "" {
		return false, authorization.ReasonSignatureInvalid, nil
	}
	if err != nil {
		return false, authorization.ReasonDependencyUnavailable, err
	}
	pub, err := parsePublicKeyPEM(pubPEM)
	if err != nil {
		return false, authorization.ReasonSignatureInvalid, fmt.Errorf("parse public key: %w", err)
	}
	ok, verr := env.VerifyAuthenticated(pub)
	if verr != nil {
		return false, authorization.ReasonSignatureInvalid, verr
	}
	if !ok {
		return false, authorization.ReasonSignatureInvalid, nil
	}
	return true, "", nil
}

func parsePublicKeyPEM(pemData string) (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, errors.New("no PEM block")
	}
	if k, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		if ecdsaPub, ok := k.(*ecdsa.PublicKey); ok {
			return ecdsaPub, nil
		}
	}
	if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if priv, ok := k.(*ecdsa.PrivateKey); ok {
			return &priv.PublicKey, nil
		}
	}
	return nil, errors.New("unsupported public key PEM")
}
