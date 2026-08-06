// Package contractmigration implements the WP8 DB-side contract migration
// pattern (04 §WP8 / 06 V-CONTRACT-MIGRATION).
//
// It provides the durability / projection half of a contract change on top of
// MySQL while keeping the chain-authoritative state root supreme: MySQL can
// mirror the on-chain proposal/state-root, can shadow-read the expanded layout,
// can rebuild projections, but it MUST NOT override a newer chain-authoritative
// root (ErrNotAuthority). MySQL is a mirror, never the source of truth.
//
// The on-chain source of truth is ContractUpgradeProposal.sol. This package
// mirrors only the projected, queryable form and always defers to the chain
// root recorded in migration_authority_ledger (created by migration up65).
package contractmigration

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
)

// ---------------------------------------------------------------------------
// Errors (fail-closed)
// ---------------------------------------------------------------------------

var (
	// ErrNotAuthority is returned when a mirroring write would override a
	// chain-authoritative state root. The chain is the authority; MySQL must
	// never override it.
	ErrNotAuthority = errors.New("contractmigration: mysql mirror may not override chain authority")
	// ErrShadowMismatch is returned when the expanded column diverges from the
	// legacy column after expansion (shadow read failed).
	ErrShadowMismatch = errors.New("contractmigration: shadow read mismatch between expanded and legacy storage")
	// ErrEmptyPlan guards against running a no-op expand/contract plan.
	ErrEmptyPlan = errors.New("contractmigration: empty plan")
)

// SourceOfTruth ranks a state root in the authority ledger.
type SourceOfTruth string

const (
	SourceChain  SourceOfTruth = "CHAIN"
	SourceMirror SourceOfTruth = "MIRROR"
	SourceLegacy SourceOfTruth = "LEGACY"
)

// store is the SQL surface the package needs; it is *sql.DB-compatible and
// implemented by real *sql.DB so production and integration tests share it.
type store interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (RowIter, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// RowIter is the read-iterator subset of *sql.Rows needed for projection
// scanning; *sql.Rows satisfies it directly (sqlRowsAdapter not needed because
// *sql.Rows already has these methods).
type RowIter interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close() error
}

// ---------------------------------------------------------------------------
// Migration root
// ---------------------------------------------------------------------------

// StateRow describes one chain-authoritative object state for a migration root.
type StateRow struct {
	ObjectType   string
	ObjectID     string
	StateRootHex string // 0x<64>
}

// ComputeMigrationRoot returns a deterministic SHA-256 over the state rows in
// the order given. Identical state always yields the identical root, so a MySQL
// mirror can be compared against the on-chain root (migration-前后状态根一致).
func ComputeMigrationRoot(rows []StateRow) string {
	h := sha256.New()
	for _, r := range rows {
		h.Write([]byte(r.ObjectType))
		h.Write([]byte{0x00})
		h.Write([]byte(r.ObjectID))
		h.Write([]byte{0x00})
		h.Write([]byte(r.StateRootHex))
	}
	return "0x" + hex.EncodeToString(h.Sum(nil))
}

// ---------------------------------------------------------------------------
// Shadow read (expand-and-compare)
// ---------------------------------------------------------------------------

// ShadowRead compares the expanded (new) rendering against the legacy (old)
// rendering for one object during an expand/contract change. Equality is the
// precondition for contracting the old storage.
func ShadowRead(expanded string, legacy string) error {
	if expanded != legacy {
		return fmt.Errorf("%w: expanded=%q legacy=%q", ErrShadowMismatch, expanded, legacy)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Expand / contract coordination
// ---------------------------------------------------------------------------

// ExpandContractPlan describes the order-safe phases of an expand/contract
// change: expand (add new storage), shadow-read (compare), contract (drop the
// legacy storage).
type ExpandContractPlan struct {
	ObjectType        string
	ExpandStatement   string
	ContractStatement string
}

// ExpandContract runs the expand phase (idempotent DDL adding the new column
// or table). Contract must only run after a successful shadow read.
func ExpandContract(ctx context.Context, db store, plan ExpandContractPlan) error {
	if plan.ExpandStatement == "" {
		return ErrEmptyPlan
	}
	if _, err := db.ExecContext(ctx, plan.ExpandStatement); err != nil {
		return fmt.Errorf("contractmigration: expand: %w", err)
	}
	return nil
}

// ContractPhase drops the legacy storage. It must only be called after the
// operator's shadow read confirmed expansion == legacy.
func ContractPhase(ctx context.Context, db store, plan ExpandContractPlan) error {
	if plan.ContractStatement == "" {
		return ErrEmptyPlan
	}
	if _, err := db.ExecContext(ctx, plan.ContractStatement); err != nil {
		return fmt.Errorf("contractmigration: contract: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Projection rebuild
// ---------------------------------------------------------------------------

// Projection is a derived, queryable row over authoritative source rows.
type Projection struct {
	ProjectionID string
	ObjectID     string
	PayloadJSON  string
}

// RebuildProjection recomputes a projection from srcQuery. Each source row
// yields one projection row written via upsert. It is a deterministic function
// of the source, so a diverged projection is discoverable by re-running it.
func RebuildProjection(
	ctx context.Context,
	q queryer,
	upsert func(context.Context, Projection) error,
	srcQuery string,
) (inserted int, err error) {
	rows, err := q.QueryContext(ctx, srcQuery)
	if err != nil {
		return 0, fmt.Errorf("contractmigration: projection source: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var oid, payload string
		if err := rows.Scan(&oid, &payload); err != nil {
			return inserted, fmt.Errorf("contractmigration: projection scan: %w", err)
		}
		p := Projection{ProjectionID: DeriveProjectionID(oid), ObjectID: oid, PayloadJSON: payload}
		if err := upsert(ctx, p); err != nil {
			return inserted, fmt.Errorf("contractmigration: projection upsert: %w", err)
		}
		inserted++
	}
	if err := rows.Err(); err != nil {
		return inserted, fmt.Errorf("contractmigration: projection iterate: %w", err)
	}
	return inserted, nil
}

func DeriveProjectionID(objectID string) string {
	s := sha256.Sum256([]byte("projection:" + objectID))
	return "0x" + hex.EncodeToString(s[:])
}

// queryer is the querying surface for a projection source.
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (RowIter, error)
}

// ---------------------------------------------------------------------------
// Authority guard (MySQL does NOT override the chain)
// ---------------------------------------------------------------------------

// Authority is the highest-ranked recorded root for an object in
// migration_authority_ledger (see up65).
type Authority struct {
	ObjectID         string
	StateRootHex     string
	Source           SourceOfTruth
	MigrationApplyAt string
}

// LoadAuthority reads the highest-ranked authority row for an object. A missing
// row returns a zero Authority (nil error).
func LoadAuthority(ctx context.Context, db store, objectID string) (Authority, error) {
	row := db.QueryRowContext(ctx,
		`SELECT object_id, state_root, source_of_truth, applied_at
		   FROM migration_authority_ledger
		  WHERE object_id = ?
		  ORDER BY CASE source_of_truth WHEN 'CHAIN' THEN 0 WHEN 'MIRROR' THEN 1 ELSE 2 END,
		           applied_at DESC
		  LIMIT 1`, objectID)
	var a Authority
	var src string
	err := row.Scan(&a.ObjectID, &a.StateRootHex, &src, &a.MigrationApplyAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Authority{}, nil
	}
	if err != nil {
		return Authority{}, fmt.Errorf("contractmigration: load authority: %w", err)
	}
	a.Source = SourceOfTruth(src)
	return a, nil
}

// MirrorState records an off-chain (MIRROR) root for an object, refusing to
// diverge from an existing CHAIN root. This enforces "MySQL cannot override the
// chain": a chain-anchored object can only be mirrored with the exact root.
func MirrorState(ctx context.Context, db store, objectID, stateRootHex string) error {
	cur, err := LoadAuthority(ctx, db, objectID)
	if err != nil {
		return err
	}
	if cur.Source == SourceChain && cur.StateRootHex != stateRootHex {
		return fmt.Errorf("%w: object %q chain root=%s mirror=%s",
			ErrNotAuthority, objectID, cur.StateRootHex, stateRootHex)
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO migration_authority_ledger (object_id, state_root, source_of_truth)
		 VALUES (?, ?, 'MIRROR')
		 ON DUPLICATE KEY UPDATE state_root = VALUES(state_root)`,
		objectID, stateRootHex)
	if err != nil {
		return fmt.Errorf("contractmigration: mirror state: %w", err)
	}
	return nil
}

// AnchorChainState records that the chain has authoritatively confirmed a root.
// After this, any diverging MIRROR write for the object is refused.
func AnchorChainState(ctx context.Context, db store, objectID, stateRootHex string) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO migration_authority_ledger (object_id, state_root, source_of_truth)
		 VALUES (?, ?, 'CHAIN')
		 ON DUPLICATE KEY UPDATE
		   state_root = IF(source_of_truth='MIRROR', VALUES(state_root), state_root),
		   source_of_truth = 'CHAIN'`,
		objectID, stateRootHex)
	if err != nil {
		return fmt.Errorf("contractmigration: anchor chain state: %w", err)
	}
	return nil
}
