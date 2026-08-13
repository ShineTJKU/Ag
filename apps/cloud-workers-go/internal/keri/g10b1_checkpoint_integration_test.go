//go:build integration

package keri

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

// G10-B B1: Go authoritative checkpoint.
//
// Produces the checkpoint record that REPLACES Python rollback as the
// recovery basis (B1 decision: retire runtime rollback; recovery = Go DB
// backup → DurableKELStore → authoritative state reconstruction).
//
//   go test -tags=integration -run TestG10B1 ./internal/keri/

type checkpoint struct {
	Authority         string `json:"authority"`
	SchemaVersion     int    `json:"schema_version"`
	SchemaSource      string `json:"schema_source"`
	AIDCount          int    `json:"aid_count"`
	AIDs              []checkpointAID `json:"aids"`
	KELHistoryCount   int64  `json:"kel_history_count"`
	SlotVersionCount  int64  `json:"slot_version_count"`
	BackupID          string `json:"backup_id"`
	Timestamp         string `json:"timestamp"`
}

type checkpointAID struct {
	AID          string `json:"aid"`
	Seq          int64  `json:"sequence"`
	Ilk          string `json:"ilk"`
	CurrentTip   string `json:"current_tip_digest"`
	EventDigest  string `json:"current_event_digest"`
}

// TestG10B1_AuthoritativeCheckpoint builds a KEL, then emits the checkpoint.
func TestG10B1_AuthoritativeCheckpoint(t *testing.T) {
	db := kelTestBootstrap(t)
	ds, err := NewDurableKELStore(db)
	if err != nil {
		t.Fatalf("durable: %v", err)
	}
	ctx := context.Background()

	// establish a KEL: ICP -> ROT (with next pre-commit) -> ixn
	k0, k1, k2 := g8NewKey(), g8NewKey(), g8NewKey()
	_, icpRaw := g8IcpRaw(k0, k1)
	sig0 := k0.sign(icpRaw, 0)
	if err := g9bReplay(t, ds, json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, k0.qb64, 0, "icp"); err != nil {
		t.Fatalf("icp: %v", err)
	}
	rotRaw := g8RotRawWithNext(k0.qb64, k1, k2, icpRaw, 1)
	sig1 := k1.sign(rotRaw, 0)
	if err := g9bReplay(t, ds, json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}}, k0.qb64, 1, "rot"); err != nil {
		t.Fatalf("rot: %v", err)
	}

	cp, err := buildCheckpoint(ctx, ds)
	if err != nil {
		t.Fatalf("checkpoint: %v", err)
	}
	if cp.Authority != "GO" {
		t.Fatalf("authority=%s", cp.Authority)
	}
	if cp.AIDCount != 1 {
		t.Fatalf("aid count=%d want 1", cp.AIDCount)
	}
	if cp.AIDs[0].Seq != 1 || cp.AIDs[0].Ilk != "rot" {
		t.Fatalf("aid state: %+v", cp.AIDs[0])
	}
	if cp.KELHistoryCount < 2 || cp.SlotVersionCount < 2 {
		t.Fatalf("history=%d slots=%d (want >=2)", cp.KELHistoryCount, cp.SlotVersionCount)
	}
	if cp.BackupID == "" || cp.Timestamp == "" {
		t.Fatalf("checkpoint missing backup id/timestamp")
	}
	b, _ := json.MarshalIndent(cp, "", "  ")
	t.Logf("CHECKPOINT: %s", b)
}

// buildCheckpoint is the B1 checkpoint generator (reusable by ops).
func buildCheckpoint(ctx context.Context, ds *DurableKELStore) (*checkpoint, error) {
	cp := &checkpoint{Authority: "GO", Timestamp: time.Now().UTC().Format(time.RFC3339)}
	// schema version
	if err := ds.db.QueryRowContext(ctx, `SELECT schema_version FROM schema_metadata ORDER BY schema_version DESC LIMIT 1`).Scan(&cp.SchemaVersion); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	cp.SchemaSource = "aegisdrive_rm2_test (durable kel_* schema)"
	// AIDs + per-AID state
	aids, err := ds.LoadAllAIDs(ctx)
	if err != nil {
		return nil, err
	}
	cp.AIDCount = len(aids)
	for _, aid := range aids {
		st, err := ds.LoadCurrentState(ctx, aid)
		if err != nil {
			return nil, err
		}
		cp.AIDs = append(cp.AIDs, checkpointAID{
			AID: aid, Seq: st.Seq, Ilk: st.Ilk,
			CurrentTip: st.LastDigest, EventDigest: st.LastDigest,
		})
	}
	// history counts
	if err := ds.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM kel_events`).Scan(&cp.KELHistoryCount); err != nil {
		return nil, err
	}
	if err := ds.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM kel_slot_versions`).Scan(&cp.SlotVersionCount); err != nil {
		return nil, err
	}
	// backup identifier (mysql backup marker; real ops would use mysqldump id)
	cp.BackupID = fmt.Sprintf("ckpt-%d-%s", time.Now().Unix(), cp.AIDs[0].CurrentTip[:8])
	return cp, nil
}

var _ = os.Getenv
var _ = sql.ErrNoRows
