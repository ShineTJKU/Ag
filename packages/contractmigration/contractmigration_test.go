package contractmigration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestComputeMigrationRootDeterministic(t *testing.T) {
	mk := func() []StateRow {
		return []StateRow{
			{ObjectType: "ContractUpgradeProposal", ObjectID: "0x0001", StateRootHex: "0x" + rep("a", 64)},
			{ObjectType: "ContractUpgradeProposal", ObjectID: "0x0002", StateRootHex: "0x" + rep("b", 64)},
		}
	}
	r1 := ComputeMigrationRoot(mk())
	r2 := ComputeMigrationRoot(mk())
	if r1 != r2 {
		t.Fatalf("root not deterministic: %s vs %s", r1, r2)
	}
	rows := mk()
	rows[0].ObjectID = "0x0009"
	if r3 := ComputeMigrationRoot(rows); r3 == r1 {
		t.Fatal("root did not change when object id changed")
	}
	if len(r1) != 66 || r1[:2] != "0x" {
		t.Fatalf("root malformed: %q", r1)
	}
}

func TestShadowRead(t *testing.T) {
	if err := ShadowRead("0xabc", "0xabc"); err != nil {
		t.Fatalf("matching shadow should pass: %v", err)
	}
	if err := ShadowRead("0xabc", "0xdef"); !errors.Is(err, ErrShadowMismatch) {
		t.Fatalf("diverging shadow must fail closed: %v", err)
	}
}

func TestRebuildProjection(t *testing.T) {
	src := fakeQueryer{rows: [][2]string{{"v1", "{\"a\":1}"}, {"v2", "{\"b\":2}"}}}
	var got []Projection
	upsert := func(_ context.Context, p Projection) error {
		got = append(got, p)
		return nil
	}
	n, err := RebuildProjection(context.Background(), src, upsert, "SELECT id, payload FROM src")
	if err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	if n != 2 || len(got) != 2 {
		t.Fatalf("expected 2 projections, got %d (inserted=%d)", len(got), n)
	}
	if got[0].ObjectID != "v1" || got[0].PayloadJSON != "{\"a\":1}" {
		t.Fatalf("unexpected first projection: %+v", got[0])
	}
	if got[0].ProjectionID != DeriveProjectionID("v1") || got[1].ProjectionID != DeriveProjectionID("v2") {
		t.Fatalf("projection ids not derived: %+v", got)
	}
	if got[0].ProjectionID == got[1].ProjectionID {
		t.Fatalf("projection ids collide: %s", got[0].ProjectionID)
	}
}

func TestEmptyPlanRejected(t *testing.T) {
	ctx := context.Background()
	db := &fakeStore{}
	if err := ExpandContract(ctx, db, ExpandContractPlan{}); !errors.Is(err, ErrEmptyPlan) {
		t.Fatalf("empty expand must be ErrEmptyPlan, got: %v", err)
	}
	if err := ContractPhase(ctx, db, ExpandContractPlan{}); !errors.Is(err, ErrEmptyPlan) {
		t.Fatalf("empty contract must be ErrEmptyPlan, got: %v", err)
	}
}

func rep(ch string, n int) string {
	out := make([]byte, n)
	for i := range out {
		out[i] = ch[0]
	}
	return string(out)
}

// ---- fake RowIter (projection source) --------------------------------------

type fakeRowIter struct {
	rows [][2]string
	idx  int
}

func (f *fakeRowIter) Next() bool {
	if f.idx >= len(f.rows) {
		return false
	}
	f.idx++
	return true
}

func (f *fakeRowIter) Scan(dest ...any) error {
	if f.idx <= 0 || f.idx > len(f.rows) {
		return errors.New("no row")
	}
	r := f.rows[f.idx-1]
	s1, ok1 := dest[0].(*string)
	s2, ok2 := dest[1].(*string)
	if !ok1 || !ok2 {
		return fmt.Errorf("bad scan dest types")
	}
	*s1 = r[0]
	*s2 = r[1]
	return nil
}

func (f *fakeRowIter) Err() error   { return nil }
func (f *fakeRowIter) Close() error { return nil }

type fakeQueryer struct{ rows [][2]string }

func (f fakeQueryer) QueryContext(_ context.Context, _ string, _ ...any) (RowIter, error) {
	cp := make([][2]string, len(f.rows))
	copy(cp, f.rows)
	return &fakeRowIter{rows: cp}, nil
}

// ---- fake store (authority ledger) ------------------------------------------

type ledgerRec struct {
	ObjectID string
	Root     string
	Source   string
	Applied  string
}

type fakeStore struct {
	mu     sync.Mutex
	ledger map[string]ledgerRec
}

func (f *fakeStore) ExecContext(_ context.Context, q string, args ...any) (sql.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ledger == nil {
		f.ledger = map[string]ledgerRec{}
	}
	oid := args[0].(string)
	root := args[1].(string)
	src := args[2].(string)
	cur, exists := f.ledger[oid]
	if exists && cur.Source == "CHAIN" && cur.Root != root && src == "MIRROR" {
		return nil, fmt.Errorf("%w: object %q chain root=%s mirror=%s", ErrNotAuthority, oid, cur.Root, root)
	}
	if exists && src == "CHAIN" && cur.Source == "MIRROR" {
		f.ledger[oid] = ledgerRec{oid, root, "CHAIN", "t"}
		return fakeResult{}, nil
	}
	f.ledger[oid] = ledgerRec{oid, root, src, "t"}
	return fakeResult{}, nil
}

func (f *fakeStore) QueryContext(_ context.Context, _ string, _ ...any) (RowIter, error) {
	return &fakeRowIter{}, nil
}

func (f *fakeStore) QueryRowContext(_ context.Context, _ string, _ ...any) *sql.Row {
	return nil
}

type fakeResult struct{}

func (fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (fakeResult) RowsAffected() (int64, error) { return 1, nil }
