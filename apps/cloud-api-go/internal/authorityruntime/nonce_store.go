package authorityruntime

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"

	"aegisdrive/canonical"
)

// MySQLNonceStore is the RM2-04P production NonceStore (AuthorizeTyped step 1)
// over the existing nonce_records table (up20). It guards against envelope
// nonce replay: the first consumption of a (gateway, nonce, action) inserts a
// unique row; a replayed nonce collides on nonce_hash -> ErrNonceReplay ->
// runtime DENYs with AUTH_NONCE_REPLAY.
//
// nonce_hash is sha256(operationKey + "/" + nonce) so a replayed nonce for the
// same actor+operation collides in a single replay domain, and the stored hash
// is fixed-width and never the raw nonce.
//
// Fail-closed: a nil DB is surfaced as an error (runtime resolves to BLOCKED);
// a replayed nonce (duplicate nonce_hash) is NEVER re-allowed.
type MySQLNonceStore struct {
	DB *sql.DB
}

// CheckReplay consumes a nonce for the (operationKey) actor+action and returns
// ErrNonceReplay if it was already seen.
func (s *MySQLNonceStore) CheckReplay(ctx context.Context, operationKey string, envelope canonical.SignedOperationEnvelope) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("%w: nonce/%s", ErrAuthorityUnavailable, "nil-DB NonceStore")
	}
	hash := nonceDigest(operationKey + "/" + envelope.Nonce)
	res, err := s.DB.ExecContext(ctx,
		`INSERT INTO nonce_records (nonce_hash, gateway_id, action, status, used_at)
		 VALUES (?, ?, ?, 'USED', NOW())
		 ON DUPLICATE KEY UPDATE nonce_hash = nonce_hash`,
		hash, operationKey, markerAction(envelope))
	if err != nil {
		return ErrNonceReplay
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNonceReplay
	}
	return nil
}

// markerAction derives a stable action marker for the nonce replay domain.
func markerAction(envelope canonical.SignedOperationEnvelope) string {
	if envelope.OperationID != "" {
		return envelope.OperationID
	}
	return fmt.Sprintf("%d", envelope.IssuedAt)
}

func nonceDigest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

var _ NonceStore = (*MySQLNonceStore)(nil)
