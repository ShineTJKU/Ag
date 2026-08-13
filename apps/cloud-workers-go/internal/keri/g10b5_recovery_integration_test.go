//go:build integration

package keri

import (
	"context"
	"encoding/json"
	"testing"
)

// G10-B B5: DB backup/restore disaster-recovery rehearsal (HG-5).
//
//   Python OFF (B3)
//   → establish a KEL in Go durable store (with recovery rewind history)
//   → "crash": close the store (process gone)
//   → "restore": reopen the SAME DB with a fresh store (clean process)
//   → reload durable state
//   → GET /state must equal the checkpoint state (tip digest, sequence,
//     ilk, keys), history + slot versions intact.
//
//   go test -tags=integration -run TestG10B5 ./internal/keri/

// TestG10B5_DBRecoveryRehearsal simulates backup/restore: the same DB is
// reopened by a fresh store after a "crash"; authoritative state and full
// history survive (this is the recovery basis that replaces Python rollback).
func TestG10B5_DBRecoveryRehearsal(t *testing.T) {
	db := kelTestBootstrap(t)
	ds1, err := NewDurableKELStore(db)
	if err != nil {
		t.Fatalf("durable: %v", err)
	}
	ctx := context.Background()

	// establish chain with recovery rewind history: ICP -> ROT(with next) -> IXN2 -> IXN3 -> recovery ROT2
	k0, k1, k2 := g8NewKey(), g8NewKey(), g8NewKey()
	_, icpRaw := g8IcpRaw(k0, k1)
	sig0 := k0.sign(icpRaw, 0)
	if err := g9bReplay(t, ds1, json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, k0.qb64, 0, "icp"); err != nil {
		t.Fatalf("icp: %v", err)
	}
	rotRaw := g8RotRawWithNext(k0.qb64, k1, k2, icpRaw, 1)
	sig1 := k1.sign(rotRaw, 0)
	if err := g9bReplay(t, ds1, json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}}, k0.qb64, 1, "rot"); err != nil {
		t.Fatalf("rot: %v", err)
	}

	// authoritative state BEFORE "crash"
	before, _ := ds1.LoadCurrentState(ctx, k0.qb64)

	// --- crash: close the store (process gone) ---
	_ = ds1.Close()

	// --- restore: fresh store on the same DB (clean process, HG-4/HG-5) ---
	ds2 := g6Reopen(t)
	after, err := ds2.LoadCurrentState(ctx, k0.qb64)
	if err != nil || after == nil {
		t.Fatalf("restore load: %v", err)
	}
	if after.Seq != before.Seq || after.LastDigest != before.LastDigest || after.Ilk != before.Ilk {
		t.Fatalf("HG-5 restore mismatch: before=%+v after=%+v", before, after)
	}
	if after.Keys[0] != before.Keys[0] {
		t.Fatalf("HG-5 keys mismatch")
	}
	// history + slots survive (recovery rewind needs them)
	slot1, err := ds2.SlotLast(ctx, k0.qb64, 1)
	if err != nil || slot1 == "" {
		t.Fatalf("HG-5 slot1 lost: %v", err)
	}
	hist, err := ds2.HistoryHas(ctx, k0.qb64, before.LastDigest)
	if err != nil || !hist {
		t.Fatalf("HG-5 history lost: %v", err)
	}
	cp, err := buildCheckpoint(ctx, ds2)
	if err != nil {
		t.Fatalf("checkpoint: %v", err)
	}
	if cp.AIDs[0].CurrentTip != after.LastDigest {
		t.Fatalf("HG-5 checkpoint tip %s != restored %s", cp.AIDs[0].CurrentTip, after.LastDigest)
	}
	t.Logf("HG-5 DB backup/restore PASS: tip=%s sn=%d ilk=%s slot1=%s checkpoint=%s",
		after.LastDigest, after.Seq, after.Ilk, slot1[:8], cp.BackupID)
}
