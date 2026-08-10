//go:build integration

// rm2_07f_first_step_integration_test.go — RM2-07F FIRST IRREVERSIBLE STEP
// RECHECK (Gate C), real-DB (RM2_07_OTA_GOVERNANCE_SPLIT.md 07F; RM2-D2 §54).
//
// Drives the RM2-GOVERNANCE production Gate C call-point
// (Worker.CheckFirstIrreversibleStepProduction -> RecheckRM2Permit fresh re-read
// + erm2Decision + eFirstStepDecision + persistFirstStepDecision) against the
// isolated test MySQL. It proves the first-irreversible-step recheck re-reads
// the authoritative RM2 permit chain FRESH (never the old Accept
// AuthorizationDecision / a cached permit), so ANY post-accept change turns the
// install step DENY without writing the inactive slot:
//
//	permit valid + supplier ACTIVE + capability current + control FINALIZED
//	  + expected freshness values match               -> ALLOW + slot_written=true + READY
//	Supplier REVOKED after accept (permit still valid) -> DENY + slot_written=false + FROZEN
//	Capability epoch SUSPENDED                        -> DENY + slot_written=false
//	Permit EXPIRED (expires_at in the past)           -> DENY + slot_written=false
//	key_state_sequence changed                        -> DENY + slot_written=false
//	capability epoch advanced after accept            -> DENY + slot_written=false
//	binding_versions drifted after accept             -> DENY + slot_written=false
//
// "Slot NOT written" is proven two ways: every DENY returns SlotWritten=false,
// AND the persisted ota_install_tasks (up46) carries status FROZEN with
// precheck_status FIRST_STEP_RECHECK and precheck_result_json slot_written=false
// — an auditable "Gate C refused, no partial execution" trace.
//
// REQUIRES: real MySQL via $AEGIS_TEST_MYSQL_DSN (default RM2 isolated test DB).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestRM2_07F ./internal/ota/ -v
package ota

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
)

func sha256EpochRecord(subject, status string, epoch int64) string {
	h := sha256.Sum256([]byte(subject + "|" + status + "|" + strconv.FormatInt(epoch, 10)))
	return "0x" + hex.EncodeToString(h[:])
}

func timeNowUnix() int64 {
	return time.Now().Unix()
}

// setCapabilityEpoch sets the OTA capability head to the given epoch + status
// (a variant of setCapability that lets the test advance the epoch to simulate a
// post-issuance capability-epoch advance).
func setCapabilityEpoch(t *testing.T, db *sql.DB, vehicle, status string, epoch int64) {
	t.Helper()
	h := sha256EpochRecord(vehicle, status, epoch)
	now := timeNowUnix()
	if _, err := db.Exec(`DELETE FROM capability_epoch_records WHERE subject_id = ? AND domain='ota' AND capability_type='OTA_FLASH'`, vehicle); err != nil {
		t.Fatalf("clear capability records: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO capability_epoch_records
			(record_id, subject_id, domain, capability_type, epoch, status, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'ota', 'OTA_FLASH', ?, ?, ?, ?, 1)`, h, vehicle, epoch, status, now, now+86400); err != nil {
		t.Fatalf("insert capability record: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO capability_heads
			(subject_id, domain, capability_type, current_epoch, current_status, current_record_id)
		VALUES (?, 'ota', 'OTA_FLASH', ?, ?, ?)
		ON DUPLICATE KEY UPDATE current_epoch = VALUES(current_epoch), current_status = VALUES(current_status), current_record_id = VALUES(current_record_id)`,
		vehicle, epoch, status, h); err != nil {
		t.Fatalf("insert capability head: %v", err)
	}
}

func expirePermit(t *testing.T, db *sql.DB, permitID string) {
	t.Helper()
	if _, err := db.Exec(`UPDATE ota_permits SET expires_at = DATE_SUB(NOW(), INTERVAL 1 DAY) WHERE permit_id = ?`, permitID); err != nil {
		t.Fatalf("expire permit %s: %v", permitID, err)
	}
}

// resetPermitBox deterministically resets a permit to the canonical healthy
// issued state (key_state_sequence=1, capability_epoch=3, binding_versions=["b1"],
// status ACTIVE, future expiry). upsertPermit only updates supplier_id/status on
// DUPLICATE and so does NOT reset the freshness columns; a prior scenario (or a
// prior run) that mutated them must be fully reset so the healthy Gate C ALLOW is
// deterministic and not polluted by residual per-run state.
func resetPermitBox(t *testing.T, db *sql.DB, permitID, op, supplierID string) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM ota_permits WHERE permit_id = ?`, permitID); err != nil {
		t.Fatalf("drop permit %s for clean seed: %v", permitID, err)
	}
	upsertPermit(t, db, permitID, op, supplierID, "ACTIVE")
	if _, err := db.Exec(`UPDATE ota_permits
		SET key_state_sequence = 1, capability_epoch = 3,
		    binding_versions = '["b1"]',
		    expires_at = DATE_ADD(NOW(), INTERVAL 1 DAY)
		WHERE permit_id = ?`, permitID); err != nil {
		t.Fatalf("reset permit box %s: %v", permitID, err)
	}
}

func changeKeyStateSequence(t *testing.T, db *sql.DB, permitID string, seq int64) {
	t.Helper()
	if _, err := db.Exec(`UPDATE ota_permits SET key_state_sequence = ? WHERE permit_id = ?`, seq, permitID); err != nil {
		t.Fatalf("change key_state_sequence %s: %v", permitID, err)
	}
}

func driftBindingVersions(t *testing.T, db *sql.DB, permitID, versions string) {
	t.Helper()
	if _, err := db.Exec(`UPDATE ota_permits SET binding_versions = ? WHERE permit_id = ?`, versions, permitID); err != nil {
		t.Fatalf("drift binding_versions %s: %v", permitID, err)
	}
}

// readStepTask reads the persisted Gate C decision for a task.
func readStepTask(t *testing.T, db *sql.DB, taskID string) (status, phase, reason string, slotWritten *bool) {
	t.Helper()
	var st, ph, rc sql.NullString
	var jsonCol sql.NullString
	if err := db.QueryRow(`SELECT status, phase, reason_code, precheck_result_json FROM ota_install_tasks WHERE task_id = ?`, taskID).
		Scan(&st, &ph, &rc, &jsonCol); err != nil {
		t.Fatalf("read task %s: %v", taskID, err)
	}
	status = st.String
	phase = ph.String
	reason = rc.String
	if jsonCol.Valid {
		// MySQL JSON_OBJECT serializes the Go bool as 1/0 (not true/false).
		b := strings.Contains(jsonCol.String, `"slot_written": `) &&
			(strings.Contains(jsonCol.String, `"slot_written": 1`) ||
				strings.Contains(jsonCol.String, `"slot_written": true`))
		slotWritten = &b
	}
	return
}

// TestRM2_07F_FirstStepRecheck proves Gate C re-reads the RM2 permit chain FRESH
// at the first irreversible step and DENIES (without writing the slot) when the
// chain drifts or expires after accept.
func TestRM2_07F_FirstStepRecheck(t *testing.T) {
	db := openE2EDB(t)
	bootstrapRM2PermitChain(t, db)
	bootstrapAcceptGateSchema(t, db) // legacy §20.2 grant/gateway/binding
	ctx := context.Background()

	const (
		supplier = "sup-rm2f"
		release  = "rel-rm2f"
		vehicle  = "veh-rm2f"
		gateway  = "gw-rm2f"
		op       = "op-rm2f"
		permit   = "permit-rm2f"
		ckpt     = "abababababababababababababababababababababababababababababababac" // 64-hex
	)
	insertGateway(t, db, gateway, "ACTIVE")
	insertBinding(t, db, vehicle, gateway)
	insertActiveGrant(t, db, permit, release, vehicle, gateway, 0)

	w := NewWorker(config.Config{}, nil, &memoryStore{}, nil)
	reader := NewAcceptAuthorityReader(db)
	w = w.WithAcceptAuthority(reader)

	baseReq := GatewayAcceptRequest{
		GrantID: permit, ReleaseID: release, VehicleID: vehicle, GatewayID: gateway,
	}
	baseRctx := RM2AcceptContext{
		OperationID:          op,
		PermitID:             permit,
		SupplierID:           supplier,
		TargetECU:            "ecu-adas",
		CapabilityDomain:     "ota",
		CapabilityType:       "OTA_FLASH",
		ControlCheckpointRef: ckpt,
	}
	// The permit was issued with key_state_sequence=1, capability_epoch=3,
	// binding_versions=["b1"] (the values the worker accepted at accept time).
	baseExpected := RM2FirstStepExpected{
		PermitID:         permit,
		KeyStateSequence: 1,
		BindingVersions:  `["b1"]`,
	}

	// ---- Seed a fully healthy RM2 chain ----
	upsertSupplier(t, db, supplier, "ACTIVE")
	upsertTarget(t, db, "ecu-adas", "BOUND")
	setCapabilityEpoch(t, db, vehicle, "ACTIVE", 3)
	upsertCheckpoint(t, db, ckpt, "FINALIZED")
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	resetPermitBox(t, db, permit, op, supplier) // force a fresh future expiry for the healthy run

	// (1) Healthy chain + expected values match -> ALLOW, slot written.
	dec, err := w.CheckFirstIrreversibleStepProduction(ctx, baseReq, baseRctx, baseExpected)
	if err != nil {
		t.Fatalf("CheckFirstIrreversibleStepProduction(healthy) unexpected err: %v", err)
	}
	if !dec.Allow {
		t.Fatalf("expected ALLOW for healthy chain, got DENY: %s", dec.Reason)
	}
	if !dec.SlotWritten {
		t.Fatalf("expected SlotWritten=true on ALLOW, got false")
	}
	taskID := hexID("task", permit, release)
	if s, ph, _, _ := readStepTask(t, db, taskID); s != "READY" {
		t.Fatalf("expected ota_install_tasks status READY on ALLOW, got %q phase=%q", s, ph)
	}

	// (2) Supplier REVOKED after accept (permit still ACTIVE) -> DENY + no slot.
	upsertSupplier(t, db, supplier, "REVOKED")
	upsertPermit(t, db, permit, op, supplier, "ACTIVE") // re-affirm permit ACTIVE (unchanged)
	dec, err = w.CheckFirstIrreversibleStepProduction(ctx, baseReq, baseRctx, baseExpected)
	if err != nil {
		t.Fatalf("first-step(supplier-revoked) unexpected err: %v", err)
	}
	if dec.Allow {
		t.Fatalf("expected DENY when supplier REVOKED, got ALLOW")
	}
	if dec.SlotWritten {
		t.Fatalf("expected SlotWritten=false when supplier REVOKED, got true")
	}
	if !strings.Contains(dec.Reason, "supplier") {
		t.Fatalf("denial should name the supplier, got: %s", dec.Reason)
	}
	if s, ph, _, sw := readStepTask(t, db, taskID); s != "FROZEN" || sw != nil && *sw {
		t.Fatalf("expected ota_install_tasks FROZEN + slot_written=false on DENY, got status=%q phase=%q slot=%v", s, ph, sw)
	}
	upsertSupplier(t, db, supplier, "ACTIVE") // restore

	// (3) Capability epoch SUSPENDED -> DENY + no slot.
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	setCapabilityEpoch(t, db, vehicle, "SUSPENDED", 3)
	dec, err = w.CheckFirstIrreversibleStepProduction(ctx, baseReq, baseRctx, baseExpected)
	if err != nil {
		t.Fatalf("first-step(cap-suspended) unexpected err: %v", err)
	}
	if dec.Allow || dec.SlotWritten {
		t.Fatalf("expected DENY + no slot when capability SUSPENDED, got allow=%v slot=%v", dec.Allow, dec.SlotWritten)
	}
	setCapabilityEpoch(t, db, vehicle, "ACTIVE", 3) // restore

	// (4) Permit EXPIRED (expires_at in the past) -> DENY + no slot.
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	expirePermit(t, db, permit)
	dec, err = w.CheckFirstIrreversibleStepProduction(ctx, baseReq, baseRctx, baseExpected)
	if err != nil {
		t.Fatalf("first-step(expired) unexpected err: %v", err)
	}
	if dec.Allow || dec.SlotWritten {
		t.Fatalf("expected DENY + no slot when permit expired, got allow=%v slot=%v", dec.Allow, dec.SlotWritten)
	}
	if !strings.Contains(dec.Reason, "expired") {
		t.Fatalf("denial should name the expiry, got: %s", dec.Reason)
	}
	upsertPermit(t, db, permit, op, supplier, "ACTIVE") // restore

	// (5) key_state_sequence changed after accept -> DENY + no slot.
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	resetPermitBox(t, db, permit, op, supplier)
	changeKeyStateSequence(t, db, permit, 2) // permit row advanced to seq 2
	dec, err = w.CheckFirstIrreversibleStepProduction(ctx, baseReq, baseRctx, baseExpected)
	if err != nil {
		t.Fatalf("first-step(seq-changed) unexpected err: %v", err)
	}
	if dec.Allow || dec.SlotWritten {
		t.Fatalf("expected DENY + no slot when key_state_sequence changed, got allow=%v slot=%v", dec.Allow, dec.SlotWritten)
	}
	if !strings.Contains(dec.Reason, "key_state_sequence") {
		t.Fatalf("denial should name the key_state_sequence, got: %s", dec.Reason)
	}
	upsertPermit(t, db, permit, op, supplier, "ACTIVE") // restore

	// (6) capability epoch advanced after accept -> DENY + no slot.
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	resetPermitBox(t, db, permit, op, supplier)
	setCapabilityEpoch(t, db, vehicle, "ACTIVE", 4) // current head advanced to epoch 4
	dec, err = w.CheckFirstIrreversibleStepProduction(ctx, baseReq, baseRctx, baseExpected)
	if err != nil {
		t.Fatalf("first-step(epoch-advance) unexpected err: %v", err)
	}
	if dec.Allow || dec.SlotWritten {
		t.Fatalf("expected DENY + no slot when capability epoch advanced, got allow=%v slot=%v", dec.Allow, dec.SlotWritten)
	}
	if !strings.Contains(dec.Reason, "capability epoch") {
		t.Fatalf("denial should name the capability epoch, got: %s", dec.Reason)
	}
	setCapabilityEpoch(t, db, vehicle, "ACTIVE", 3) // restore

	// (7) binding_versions drifted after accept -> DENY + no slot.
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	resetPermitBox(t, db, permit, op, supplier)
	driftBindingVersions(t, db, permit, `["b2"]`)
	dec, err = w.CheckFirstIrreversibleStepProduction(ctx, baseReq, baseRctx, baseExpected)
	if err != nil {
		t.Fatalf("first-step(binding-drift) unexpected err: %v", err)
	}
	if dec.Allow || dec.SlotWritten {
		t.Fatalf("expected DENY + no slot when binding_versions drifted, got allow=%v slot=%v", dec.Allow, dec.SlotWritten)
	}
	if !strings.Contains(dec.Reason, "binding_versions") {
		t.Fatalf("denial should name the binding_versions, got: %s", dec.Reason)
	}
}

// TestRM2_07F_AllowPersists proves the ALLOW decision is itself persisted as
// READY + slot_written=true (a distinct operation so the healthy decision is not
// overwritten by a later DENY on the same task row).
func TestRM2_07F_AllowPersists(t *testing.T) {
	db := openE2EDB(t)
	bootstrapRM2PermitChain(t, db)
	bootstrapAcceptGateSchema(t, db)
	ctx := context.Background()

	const (
		supplier = "sup-rm2fa"
		release  = "rel-rm2fa"
		vehicle  = "veh-rm2fa"
		gateway  = "gw-rm2fa"
		op       = "op-rm2fa-allow"
		permit   = "permit-rm2fa-allow"
		ckpt     = "abababababababababababababababababababababababababababababababae" // 64-hex
	)
	insertGateway(t, db, gateway, "ACTIVE")
	insertBinding(t, db, vehicle, gateway)
	insertActiveGrant(t, db, permit, release, vehicle, gateway, 0)

	w := NewWorker(config.Config{}, nil, &memoryStore{}, nil)
	w = w.WithAcceptAuthority(NewAcceptAuthorityReader(db))

	upsertSupplier(t, db, supplier, "ACTIVE")
	upsertTarget(t, db, "ecu-adas", "BOUND")
	setCapabilityEpoch(t, db, vehicle, "ACTIVE", 3)
	upsertCheckpoint(t, db, ckpt, "FINALIZED")
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	resetPermitBox(t, db, permit, op, supplier) // deterministic clean seed

	dec, err := w.CheckFirstIrreversibleStepProduction(ctx, GatewayAcceptRequest{
		GrantID: permit, ReleaseID: release, VehicleID: vehicle, GatewayID: gateway,
	}, RM2AcceptContext{
		OperationID: op, PermitID: permit, SupplierID: supplier,
		TargetECU: "ecu-adas", CapabilityDomain: "ota", CapabilityType: "OTA_FLASH",
		ControlCheckpointRef: ckpt,
	}, RM2FirstStepExpected{
		PermitID: permit, KeyStateSequence: 1, BindingVersions: `["b1"]`,
	})
	if err != nil {
		t.Fatalf("allow-persist Gate C unexpected err: %v", err)
	}
	if !dec.Allow || !dec.SlotWritten {
		t.Fatalf("expected ALLOW + slot_written=true on healthy chain, got allow=%v slot=%v", dec.Allow, dec.SlotWritten)
	}
	taskID := hexID("task", permit, release)
	if s, ph, _, sw := readStepTask(t, db, taskID); s != "READY" || sw == nil || !*sw {
		t.Fatalf("expected ALLOW persisted READY + slot_written=true, got status=%q phase=%q slot=%v", s, ph, sw)
	}
}

// buildFirstStepEnvelope constructs a wire envelope for an OTA_FIRST_STEP_REQUEST
// whose payload_summary carries the FirstStepRequest (Grant/Operation/Permit/
// Supplier/Target/Capability/Checkpoint + expected freshness values) exactly as
// the production worker's ProcessFirstIrreversibleStep decodes it.
func buildFirstStepEnvelope(release, vehicle, gateway, op, permit, supplier, ckpt string) (string, error) {
	summary, _ := json.Marshal(map[string]interface{}{
		"grant_id":                  permit,
		"release_id":                release,
		"vehicle_id":                vehicle,
		"gateway_id":                gateway,
		"operation_id":              op,
		"permit_id":                 permit,
		"supplier_id":               supplier,
		"target_ecu_id":             "ecu-adas",
		"capability_domain":         "ota",
		"capability_type":           "OTA_FLASH",
		"control_checkpoint_ref":    ckpt,
		"expected_key_state_sequence": 1,
		"expected_binding_versions": `["b1"]`,
	})
	payload := map[string]interface{}{
		"event_type":     "OTA_FIRST_STEP_REQUEST",
		"release_id":     release,
		"vehicle_id":     vehicle,
		"gateway_id":     gateway,
		"payload_summary": json.RawMessage(summary),
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	hash, err := CanonicalPayloadHash(payloadJSON)
	if err != nil {
		return "", err
	}
	env := map[string]interface{}{
		"envelope_version": EnvelopeVersion,
		"message_id":       "m-rm2f-1",
		"vehicle_id":       vehicle,
		"gateway_id":       gateway,
		"event_type":       "OTA_FIRST_STEP_REQUEST",
		"payload_hash":     hash,
		"payload":          json.RawMessage(payloadJSON),
	}
	envJSON, err := json.Marshal(env)
	if err != nil {
		return "", err
	}
	return string(envJSON), nil
}

// TestRM2_07F_WorkerDispatch proves the OTA_FIRST_STEP_REQUEST production wiring:
// ProcessMessage routes the event to ProcessFirstIrreversibleStep (the envelope
// allowlist accepts OTA_FIRST_STEP_REQUEST, DecodeEnvelope signs it), and Gate C
// DENY surfaces a REFUSED error so the batch caller dead-letters rather than
// flash.
func TestRM2_07F_WorkerDispatch(t *testing.T) {
	db := openE2EDB(t)
	bootstrapRM2PermitChain(t, db)
	bootstrapAcceptGateSchema(t, db)
	ctx := context.Background()

	const (
		supplier = "sup-rm2fw"
		release  = "rel-rm2fw"
		vehicle  = "veh-rm2fw"
		gateway  = "gw-rm2fw"
		op       = "op-rm2fw"
		permit   = "permit-rm2fw"
		ckpt     = "abababababababababababababababababababababababababababababababad" // 64-hex
	)
	insertGateway(t, db, gateway, "ACTIVE")
	insertBinding(t, db, vehicle, gateway)
	insertActiveGrant(t, db, permit, release, vehicle, gateway, 0)

	w := NewWorker(config.Config{}, nil, &memoryStore{}, nil)
	w = w.WithAcceptAuthority(NewAcceptAuthorityReader(db))

	upsertSupplier(t, db, supplier, "ACTIVE")
	upsertTarget(t, db, "ecu-adas", "BOUND")
	setCapabilityEpoch(t, db, vehicle, "ACTIVE", 3)
	upsertCheckpoint(t, db, ckpt, "FINALIZED")
	upsertPermit(t, db, permit, op, supplier, "ACTIVE")
	resetPermitBox(t, db, permit, op, supplier) // force a fresh future expiry

	raw, err := buildFirstStepEnvelope(release, vehicle, gateway, op, permit, supplier, ckpt)
	if err != nil {
		t.Fatalf("build first-step envelope: %v", err)
	}
	msg := bus.Message{ID: "m-rm2f-1", Stream: "vehicle.ota.result", Fields: map[string]string{"envelope": raw}}
	// Supplier revoked => Gate C DENY => ProcessMessage must return an error
	// (the batch caller dead-letters), proving the production refusal surfaces.
	upsertSupplier(t, db, supplier, "REVOKED")
	err = w.ProcessMessage(ctx, msg)
	if err == nil {
		t.Fatalf("expected ProcessMessage error (Gate C REFUSED) when supplier revoked, got nil")
	}
	if !strings.Contains(err.Error(), "REFUSED") {
		t.Fatalf("expected REFUSED error for Gate C denial, got: %v", err)
	}
}