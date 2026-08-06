package contractmigration

import (
	"context"
	"database/sql"
)

// dbAdapter lets a real *sql.DB satisfy the store interface. *sql.DB.QueryContext
// returns *sql.Rows, which is not directly assignable to RowIter, so we wrap it.
type dbAdapter struct {
	db *sql.DB
}

// Adapt wraps a *sql.DB so it can be passed to LoadAuthority / MirrorState /
// AnchorChainState / ExpandContract / ContractPhase.
func Adapt(db *sql.DB) store { return dbAdapter{db: db} }

func (a dbAdapter) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return a.db.ExecContext(ctx, query, args...)
}

func (a dbAdapter) QueryContext(ctx context.Context, query string, args ...any) (RowIter, error) {
	rows, err := a.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return rowsIter{rows}, nil
}

func (a dbAdapter) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return a.db.QueryRowContext(ctx, query, args...)
}

// rowsIter adapts *sql.Rows to RowIter.
type rowsIter struct{ rows *sql.Rows }

func (r rowsIter) Next() bool             { return r.rows.Next() }
func (r rowsIter) Scan(dest ...any) error { return r.rows.Scan(dest...) }
func (r rowsIter) Err() error             { return r.rows.Err() }
func (r rowsIter) Close() error           { return r.rows.Close() }

// Ensure the adapter is used in production as well as tests: queryer for
// RebuildProjection can be a store directly (it already returns RowIter).
var _ store = (*dbAdapter)(nil)
