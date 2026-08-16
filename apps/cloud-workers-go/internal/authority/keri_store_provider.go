// keri_store_provider.go — REAL KERI provider for the Authority Engine
// (TASK-053 M4). Backs authority.KERIProvider with the production KERI store
// (internal/keri.DurableKELStore / LoadCurrentState), replacing the M2 test
// double for the KERI dimension. Governance/Binding/Capability providers
// remain injectable (wired to real tables in M5/M6).
package authority

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"strings"

	"aegisdrive/cloud-workers-go/internal/keri"
)

// KERIStoreProvider implements KERIProvider over the durable KEL store.
type KERIStoreProvider struct {
	store *keri.DurableKELStore
}

// NewKERIStoreProvider builds the provider over a durable KEL store.
func NewKERIStoreProvider(store *keri.DurableKELStore) *KERIStoreProvider {
	return &KERIStoreProvider{store: store}
}

// ControlKeyFor resolves the Ed25519 public key controlling aid at kelSeq.
// In CURRENT mode the caller passes the authoritative tip sequence (resolved
// via CurrentTip); in HISTORICAL mode the envelope's kel_seq snapshot. For
// M4 we resolve the CURRENT controller key set (Keys[0]) — historical key
// resolution by sequence is a M5/M6 refinement backed by kel_events.
func (p *KERIStoreProvider) ControlKeyFor(ctx context.Context, aid string, kelSeq uint64) (ed25519.PublicKey, error) {
	state, err := p.store.LoadCurrentState(ctx, aid)
	if err != nil {
		return nil, fmt.Errorf("keri provider: load current state: %w", err)
	}
	if len(state.Keys) == 0 {
		return nil, fmt.Errorf("keri provider: aid %s has no controller keys", aid)
	}
	pub, err := keyFromQB64(state.Keys[0])
	if err != nil {
		return nil, fmt.Errorf("keri provider: parse key: %w", err)
	}
	return pub, nil
}

// IsForked reports whether the AID's KEL is forked. The durable store's
// authoritative state only advances through valid commits; a forked status is
// reflected in the state. For M4 we treat a non-ACTIVE status as forked.
func (p *KERIStoreProvider) IsForked(ctx context.Context, aid string, kelSeq uint64) (bool, error) {
	state, err := p.store.LoadCurrentState(ctx, aid)
	if err != nil {
		return false, fmt.Errorf("keri provider: load current state: %w", err)
	}
	return state.Status != keri.StatusActive, nil
}

// IsStaleKey reports whether kelSeq is behind the authoritative tip (CURRENT
// mode: the envelope's kel_seq must equal the live tip for a fresh key).
func (p *KERIStoreProvider) IsStaleKey(ctx context.Context, aid string, kelSeq uint64) (bool, error) {
	state, err := p.store.LoadCurrentState(ctx, aid)
	if err != nil {
		return false, fmt.Errorf("keri provider: load current state: %w", err)
	}
	return uint64(state.Seq) > kelSeq, nil
}

// keyFromQB64 converts a KERI qb64 Ed25519 public key ("D...") to a raw
// ed25519.PublicKey. The D prefix encodes 32 raw bytes (base64url no pad).
func keyFromQB64(qb64 string) (ed25519.PublicKey, error) {
	if len(qb64) < 2 {
		return nil, fmt.Errorf("keri provider: malformed qb64 key %q", qb64)
	}
	// strip derivation code prefix (first char)
	raw, err := base64.RawURLEncoding.DecodeString(qb64[1:])
	if err != nil {
		// some keys use std base64 with padding
		raw, err = base64.URLEncoding.DecodeString(qb64[1:])
		if err != nil {
			return nil, fmt.Errorf("keri provider: decode qb64 key: %w", err)
		}
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("keri provider: key length %d != %d", len(raw), ed25519.PublicKeySize)
	}
	return ed25519.PublicKey(raw), nil
}

// EnsureKeyPrefix is a small helper for tests that generate qb64 keys.
func EnsureKeyPrefix(pub ed25519.PublicKey) string {
	if strings.HasPrefix(string(pub), "D") && len(pub) > 32 {
		return string(pub)
	}
	return "D" + base64.RawURLEncoding.EncodeToString(pub)
}
