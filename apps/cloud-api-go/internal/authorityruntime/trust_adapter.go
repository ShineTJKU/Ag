package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SQLTrustAdapter is the RM2-04P production TrustPort (AuthorizeTyped step 7).
// Per RM2-D2 §21/§22 Trust is an INPUT recorded into the authority snapshot — it
// NEVER overrides a failing hard gate (Trust=100 cannot rescue a REVOKED
// identity; RM2-D2 §22 "Trust 不是 Authorization"). This adapter reads the
// CURRENT business-entity trust profile from entity_reputation (the V2.9.2
// unified business-reputation source; up49) and maps it to a (score, level)
// TrustState so Step 7 records a REAL trust input.
//
// Fail-closed (RM2-06C DECISION 9): a nil DB, a DB error, or an absent
// entity_reputation row for the subject resolves to ErrAuthorityUnavailable so
// the runtime BLOCKs with DEPENDENCY_UNAVAILABLE — this adapter never fabricates
// a high trust score from an unknown subject.
type SQLTrustAdapter struct {
	DB *sql.DB
}

// Resolve reads the current entity_reputation trust profile for the subject and
// returns the (score, level) TrustState input.
func (a *SQLTrustAdapter) Resolve(ctx context.Context, subjectID, domain string) (TrustState, error) {
	if a == nil || a.DB == nil {
		return TrustState{}, fmt.Errorf("%w: trust/%s", ErrAuthorityUnavailable, "nil-DB TrustPort")
	}
	var score float64
	var level string
	err := a.DB.QueryRowContext(ctx,
		`SELECT score, trust_level FROM entity_reputation WHERE subject_id = ?`, subjectID,
	).Scan(&score, &level)
	if errors.Is(err, sql.ErrNoRows) {
		return TrustState{}, fmt.Errorf("%w: trust/no-profile subject=%s", ErrAuthorityUnavailable, subjectID)
	}
	if err != nil {
		return TrustState{}, fmt.Errorf("authorityruntime: read entity_reputation trust: %w", err)
	}
	if level == "" {
		level = "UNKNOWN"
	}
	return TrustState{Score: score, Level: level}, nil
}
