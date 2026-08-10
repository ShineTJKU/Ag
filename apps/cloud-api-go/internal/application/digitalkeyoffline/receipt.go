// Package digitalkeyoffline — RM2-08E dual receipt (DeviceReceipt + GatewayReceipt).
//
// Authority: kanban RM2-08E; RM2_P2_SEQUENCING_FULL_CLOSURE §3 08E; RTM R610
// ("双回执（DeviceReceipt+GatewayReceipt）+ Reconciliation；冲突 DISPUTED 不自动
// SETTLED_SUCCESS"); RM2_P2_SCOPE_DECISIONS Offline DK（Device → signed request →
// receipt; Gateway/C++ → offline verify → consume slot → execute → receipt;
// Reconnect → Go reconciliation）; RM2-D2 §65.
//
// The C++ Gateway (RM2-08C) already produces the GatewayReceipt producer-side.
// This file is the Go REFERENCE + reconciliation-side model:
//   * GatewayReceipt — deterministic mirror of the C++ producer so a Go
//     reconciler can recompute and re-verify a gateway receipt from stored use
//     facts (slot device_receipt / gateway_receipt columns, RM2-08A up90).
//   * DeviceReceipt — the device's OWN signed receipt over the offline-use facts.
//     The device signs a canonical digest with its low-S ECDSA P-256 key (the
//     same strict posture as the offline request signature: P-256 allowlist,
//     low-S mandatory, high-S DENY). A verifier (Go reference or C++ Gateway)
//     checks it with the device public key.
//   * PairReceipts — cross-verify a DeviceReceipt against a GatewayReceipt for
//     the SAME use (same lease/slot/action/counter verdict). If the two facts do
//     not agree, the pair is MISMATCHED — the seed for RM2-08F reconciliation
//     marking the slot DISPUTED (never auto SETTLED_SUCCESS, R610 / D2 §65).
//
// SCOPE BOUNDARY: this card (08E) delivers the dual-receipt model + verification
// + pairing verdict. It does NOT implement the reconnect reconciliation WORKER
// that persists DISPUTED/RECONCILED sync state in the operation DB (that is
// RM2-08F), nor the full offline E2E + Settlement (RM2-08H).
package digitalkeyoffline

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// GatewayReceipt is the Go mirror of the C++ GatewayReceipt (RM2-08C), so a Go
// reconciler can recompute and pair a gateway receipt from the stored offline
// use facts. Field set and order mirror the C++ struct exactly — a mismatched
// schema breaks cross-language pairing.
type GatewayReceipt struct {
	ReceiptID      string `json:"receipt_id"`
	GatewayID      string `json:"gateway_id"`
	LeaseID        string `json:"lease_id"`
	DeviceID       string `json:"device_id"`
	VehicleID      string `json:"vehicle_id"`
	Action         string `json:"action"`
	SequenceNo     uint32 `json:"sequence_no"`
	Counter        uint64 `json:"counter"`
	Allow          bool   `json:"allow"`
	Status         string `json:"status"` // "ALLOW" or the frozen reason code
	VerifiedAtUnix int64  `json:"verified_at_unix"`
	ReceiptDigest  string `json:"receipt_digest"` // hex sha-256 over canonical
}

// DeviceReceipt is the device's own signed receipt confirming it was granted /
// used the offline slot. Produced with the device private key (the same identity
// that signs the offline use request), verified with the device public key.
// Signature is a DER-encoded low-S ECDSA P-256.
type DeviceReceipt struct {
	ReceiptID      string `json:"receipt_id"`
	DeviceID       string `json:"device_id"`
	LeaseID        string `json:"lease_id"`
	VehicleID      string `json:"vehicle_id"`
	GatewayID      string `json:"gateway_id"`
	Action         string `json:"action"`
	SequenceNo     uint32 `json:"sequence_no"`
	Counter        uint64 `json:"counter"`
	Status         string `json:"status"` // "ALLOW" or the frozen reason code
	VerifiedAtUnix int64  `json:"verified_at_unix"`
	Signature      []byte `json:"-"` // DER low-S ECDSA P-256, excluded from JSON
}

// PairReason codes — the reconciliation seed (RM2-08F). A MATCHED pair may be
// reconciled; a MISMATCHED pair is the DISPUTED signal (never auto success).
const (
	PairMatched    = "RECEIPT_PAIR_MATCHED"
	PairMismatched = "RECEIPT_PAIR_MISMATCHED"
	PairGatewayBad = "RECEIPT_PAIR_GATEWAY_BAD" // gateway receipt digest/integrity failed
	PairDeviceBad  = "RECEIPT_PAIR_DEVICE_BAD"  // device signature/authenticity failed
)

// ReceiptPairVerdict is the result of PairReceipts.
type ReceiptPairVerdict struct {
	Reason     string
	FactsAgree bool
	Detail     string
}

// receiptSignableJSON is the exact JSON a device signs to mint a DeviceReceipt
// (D2 §65). Field names and order are FROZEN — a change invalidates every
// existing DeviceReceipt signature and breaks C++ cross-language pairing (the
// C++ verifier must produce the same canonical hash for the same fields).
type receiptSignableJSON struct {
	ReceiptID      string `json:"receipt_id"`
	DeviceID       string `json:"device_id"`
	LeaseID        string `json:"lease_id"`
	VehicleID      string `json:"vehicle_id"`
	GatewayID      string `json:"gateway_id"`
	Action         string `json:"action"`
	SequenceNo     uint32 `json:"sequence_no"`
	Counter        uint64 `json:"counter"`
	Status         string `json:"status"`
	VerifiedAtUnix int64  `json:"verified_at_unix"`
}

// GatewayReceiptCanonical is the canonical digest-input string for a
// GatewayReceipt (mirrors the C++ gateway_receipt_canonical so a receipt minted
// by either side recomputes identically).
func GatewayReceiptCanonical(gatewayID string, lease *Lease, req *OfflineUseRequest, verdict Verdict) string {
	status := "ALLOW"
	if !verdict.Allow {
		status = verdict.ReasonCode
	}
	return "AEGIS-GATEWAY-RECEIPT\n" +
		gatewayID + "\x1f" + lease.LeaseID + "\x1f" +
		req.DeviceID + "\x1f" + req.VehicleID + "\x1f" +
		req.Action + "\x1f" + fmt.Sprintf("%d", req.SequenceNo) + "\x1f" +
		fmt.Sprintf("%d", req.Counter) + "\x1f" + status + "\x1f" +
		fmt.Sprintf("%d", verdict.VerifiedAt)
}

// GenerateGatewayReceipt mints a deterministic GatewayReceipt from the same
// canonical facts as the C++ producer (RM2-08C). It is the Go-side recompute a
// reconciler needs to re-verify a slot's gateway_receipt value against stored
// use facts.
func GenerateGatewayReceipt(gatewayID string, lease *Lease, req *OfflineUseRequest, verdict Verdict) GatewayReceipt {
	status := "ALLOW"
	if !verdict.Allow {
		status = verdict.ReasonCode
	}
	rc := GatewayReceipt{
		GatewayID:      gatewayID,
		LeaseID:        lease.LeaseID,
		DeviceID:       req.DeviceID,
		VehicleID:      req.VehicleID,
		Action:         req.Action,
		SequenceNo:     req.SequenceNo,
		Counter:        req.Counter,
		Allow:          verdict.Allow,
		Status:         status,
		VerifiedAtUnix: verdict.VerifiedAt,
	}
	canon := GatewayReceiptCanonical(gatewayID, lease, req, verdict)
	sum := sha256.Sum256([]byte(canon))
	rc.ReceiptDigest = hex.EncodeToString(sum[:])
	rc.ReceiptID = "GA-" + rc.ReceiptDigest[:16]
	return rc
}

// DeviceReceiptSigningDigest returns the canonical 32-byte digest a device signs
// for a DeviceReceipt (D2 §65). Exported so the C++ conformance suite can
// recompute the exact scheme. nil-safe fail-closed.
func DeviceReceiptSigningDigest(rc *DeviceReceipt) ([]byte, error) {
	if rc == nil {
		return nil, fmt.Errorf("device receipt nil")
	}
	obj := receiptSignableJSON{
		ReceiptID:      rc.ReceiptID,
		DeviceID:       rc.DeviceID,
		LeaseID:        rc.LeaseID,
		VehicleID:      rc.VehicleID,
		GatewayID:      rc.GatewayID,
		Action:         rc.Action,
		SequenceNo:     rc.SequenceNo,
		Counter:        rc.Counter,
		Status:         rc.Status,
		VerifiedAtUnix: rc.VerifiedAtUnix,
	}
	b, err := json.Marshal(obj)
	if err != nil {
		return nil, fmt.Errorf("device receipt marshal: %w", err)
	}
	h := sha256.Sum256(b)
	return h[:], nil
}

// SignDeviceReceipt mints and signs a DeviceReceipt with the device's private
// key (low-S ECDSA P-256). It fills receipt_id and the signature on the struct.
// Signatures are randomised per run (R/S are not golden constants) — the
// canonical signing digest is the deterministic cross-language contract.
func SignDeviceReceipt(priv *ecdsa.PrivateKey, rc *DeviceReceipt) error {
	if priv == nil || rc == nil {
		return fmt.Errorf("sign device receipt: nil key or receipt")
	}
	if rc.ReceiptID == "" {
		// Deterministic id: first 16 hex of the canonical digest (requires an
		// id before signing; re-derive after the id is set).
		rc.ReceiptID = "DV-0000000000000000"
		d, err := DeviceReceiptSigningDigest(rc)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(d)
		rc.ReceiptID = "DV-" + hex.EncodeToString(sum[:])[:16]
	}
	digest, err := DeviceReceiptSigningDigest(rc)
	if err != nil {
		return err
	}
	sig, err := signLowS(priv, digest)
	if err != nil {
		return fmt.Errorf("sign device receipt: %w", err)
	}
	rc.Signature = sig
	return nil
}

// VerifyDeviceReceipt verifies a DeviceReceipt signature against the device
// public key. Enforces the same strict posture as the offline request signature:
// P-256 allowlist, low-S mandatory, high-S DENY, r,s in (0,n). Returns false on
// any nil / malformed input (fail-closed).
func VerifyDeviceReceipt(pub *ecdsa.PublicKey, rc *DeviceReceipt) bool {
	if pub == nil || rc == nil || len(rc.Signature) == 0 {
		return false
	}
	digest, err := DeviceReceiptSigningDigest(rc)
	if err != nil {
		return false
	}
	return VerifyDERLowS(pub, digest, rc.Signature)
}

// ReceiptFactFieldsAreEqual compares the actionable facts of a DeviceReceipt and
// a GatewayReceipt that must all agree for the pair to be reconciled.
func ReceiptFactFieldsAreEqual(d *DeviceReceipt, g *GatewayReceipt) bool {
	return d.LeaseID == g.LeaseID &&
		d.DeviceID == g.DeviceID &&
		d.VehicleID == g.VehicleID &&
		d.GatewayID == g.GatewayID &&
		d.Action == g.Action &&
		d.SequenceNo == g.SequenceNo &&
		d.Counter == g.Counter &&
		d.Status == g.Status
}

// PairReceipts is the dual-receipt cross-check (D2 §65 / R610): it re-verifies
// the GatewayReceipt integrity, verifies the DeviceReceipt signature, then
// checks the two receipts agree on the actionable use facts. A MATCHED pair is
// eligible for reconciliation; a MISMATCHED pair is the DISPUTED signal that
// must NOT be auto-SETTLED_SUCCESS.
//
// devicePub is the device public key the DeviceReceipt must validate against.
// devicePub nil fails closed (PairDeviceBad). useOK is a caller-supplied hook
// for slot-level conditions (08F); nil = always acceptable.
func PairReceipts(devicePub *ecdsa.PublicKey, device *DeviceReceipt, gateway *GatewayReceipt, useOK func() bool) ReceiptPairVerdict {
	if device == nil || gateway == nil {
		return ReceiptPairVerdict{Reason: PairMismatched, FactsAgree: false, Detail: "missing receipt"}
	}
	if !VerifyDeviceReceipt(devicePub, device) {
		return ReceiptPairVerdict{Reason: PairDeviceBad, FactsAgree: false, Detail: "device receipt signature invalid"}
	}
	digest := sha256.Sum256([]byte(gatewayCanonicalFromReceipt(gateway)))
	if hex.EncodeToString(digest[:]) != gateway.ReceiptDigest {
		return ReceiptPairVerdict{Reason: PairGatewayBad, FactsAgree: false, Detail: "gateway receipt digest mismatch"}
	}
	agree := ReceiptFactFieldsAreEqual(device, gateway)
	if !agree {
		return ReceiptPairVerdict{Reason: PairMismatched, FactsAgree: false, Detail: "device and gateway receipt facts disagree"}
	}
	if useOK != nil && !useOK() {
		return ReceiptPairVerdict{Reason: PairMismatched, FactsAgree: true, Detail: "paired facts ok but slot-level condition failed"}
	}
	return ReceiptPairVerdict{Reason: PairMatched, FactsAgree: true, Detail: "dual receipt matched"}
}

// gatewayCanonicalFromReceipt recomputes the canonical gateway string from the
// struct fields (the digest-authority check inside PairReceipts).
func gatewayCanonicalFromReceipt(g *GatewayReceipt) string {
	return "AEGIS-GATEWAY-RECEIPT\n" +
		g.GatewayID + "\x1f" + g.LeaseID + "\x1f" +
		g.DeviceID + "\x1f" + g.VehicleID + "\x1f" +
		g.Action + "\x1f" + fmt.Sprintf("%d", g.SequenceNo) + "\x1f" +
		fmt.Sprintf("%d", g.Counter) + "\x1f" + g.Status + "\x1f" +
		fmt.Sprintf("%d", g.VerifiedAtUnix)
}