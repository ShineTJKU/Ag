package authorityruntime

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
)

// ecu_target_binding_gate.go — RM2-07C Multi-ECU Target Binding (Boundary B2,
// RM2_07_OTA_GOVERNANCE_SPLIT.md 07C). The OTA upgrade governance object is a
// REAL multi-ECU model (vehicle -> gateway -> ecu-adas/body/ivi), NOT a single
// opaque "target". This gate is the fail-closed authority consulted when a
// Release is bound to an explicit TargetECU:
//
//	1. Vehicle/Gateway coherence: the claimed target vehicle must exist and be
//	   bound to a gateway. A vehicle with no bound gateway (NULL) cannot host a
//	   target ECU (BINDING_INVALID).
//	2. Target-ECU existence: the target ECU MUST exist in the vehicle's
//	   on-field ECU inventory (ota_vehicle_ecus) under that vehicle+gateway. An
//	   ECU that is not in the inventory (or belongs to a different vehicle /
//	   gateway) is denied (TARGET_ECU_UNKNOWN / BINDING_INVALID).
//	3. Hardware-profile match: the claimed hardware_profile_sha256 MUST equal
//	   the ECU's persisted hardware profile. A mismatched hardware profile is
//	   denied (HARDWARE_MISMATCH) — a release cannot be targeted at a physical
//	   ECU it was not built for.
//	4. Upgrade-path legality: the claimed from_version MUST equal the ECU's
//	   installed current_version. Binding an upgrade that does not start from
//	   the ECU's actual installed firmware is denied (VERSION_MISMATCH).
//	5. Replay guard: the same release cannot be re-bound to the same
//	   vehicle+ECU twice. The DB UNIQUE(release_digest, target_vehicle,
//	   target_ecu) is the atomic guard (REPLAY_DETECTED).
//
// On success the gate RECORDS the binding atomically (INSERT into
// ota_target_ecus with a recomputed compatibility_digest). The compatibility
// digest is DERIVED SERVER-SIDE over the frozen canonical binding base — it is
// NEVER trusted from the client. Execution of the OTA install itself is
// deferred to the SIMULATED_ECU_PROVIDER (07D+); this gate only freezes that a
// binding is lawful.

// ECUReason is the stable business reason a target-ECU binding was denied.
type ECUReason string

const (
	ECUReasonBindingInvalid   ECUReason = "BINDING_INVALID"
	ECUReasonTargetUnknown    ECUReason = "TARGET_ECU_UNKNOWN"
	ECUReasonHardwareMismatch ECUReason = "HARDWARE_MISMATCH"
	ECUReasonVersionMismatch  ECUReason = "VERSION_MISMATCH"
	ECUReasonReplayDetected   ECUReason = "REPLAY_DETECTED"
	ECUReasonUnavailable      ECUReason = "DEPENDENCY_UNAVAILABLE"
)

// ECUTargetBindingResult is the gate outcome returned to the binding caller.
type ECUTargetBindingResult struct {
	Allowed             bool
	Reason              ECUReason
	CompatibilityDigest string
	TargetID            string
}

// ErrECUTargetDenied wraps a deny verdict with a stable reason.
type ErrECUTargetDenied struct {
	Reason ECUReason
}

func (e *ErrECUTargetDenied) Error() string {
	return fmt.Sprintf("ecu target binding denied: %s", e.Reason)
}

// ECUTargetBindingGate enforces the RM2-07C target-ECU binding gate over the
// real ota_vehicle_ecus + ota_target_ecus + vehicles authorities. A nil DB
// fails closed.
type ECUTargetBindingGate struct {
	DB *sql.DB
}

// CompatDigest computes the deterministic sha256 compatibility digest over the
// canonical TargetECU binding base. The digest binds release_digest +
// target_vehicle + target_ecu + hardware_profile + from_version + to_version
// (card: "Release 必须明确 target_vehicle/target_ecu/hardware_profile/
// from_version/to_version ... compatibility digest"). It is a pure function so
// the gate recomputes and persists it (client-supplied digests are ignored).
func CompatDigest(releaseDigest, targetVehicle, targetECU, hardwareProfile, fromVersion, toVersion string) string {
	h := sha256.New()
	base := "AEGIS-OTA-TARGET\n" +
		"release_digest=" + releaseDigest +
		"\ntarget_vehicle=" + targetVehicle +
		"\ntarget_ecu=" + targetECU +
		"\nhardware_profile_sha256=" + hardwareProfile +
		"\nfrom_version=" + fromVersion +
		"\nto_version=" + toVersion
	h.Write([]byte(base))
	return hex.EncodeToString(h.Sum(nil))
}

// ECUTargetParams carries the release->target-ECU binding request inputs.
type ECUTargetParams struct {
	TargetID        string
	ReleaseID       string
	ReleaseDigest   string
	SupplierID      string
	TargetVehicle   string
	TargetECU       string
	HardwareProfile string // hardware_profile_sha256
	FromVersion     string
	ToVersion       string
}

// BindTargetECU evaluates and RECORDS a release->target-ECU binding for the
// given (vehicle, ECU, release) triple. Returns *ECUTargetBindingResult with
// Allowed=true only when vehicle/gateway coherence, target-ECU existence,
// hardware-profile match, upgrade-path legality and replay all pass AND the
// binding row was inserted atomically with a server-computed
// compatibility_digest.
func (g *ECUTargetBindingGate) BindTargetECU(ctx context.Context, p ECUTargetParams) (*ECUTargetBindingResult, error) {
	if g == nil || g.DB == nil {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonUnavailable}, nil
	}
	if p.ReleaseDigest == "" || p.TargetVehicle == "" || p.TargetECU == "" ||
		p.HardwareProfile == "" || p.FromVersion == "" || p.ToVersion == "" {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonBindingInvalid}, nil
	}

	// 1. Vehicle/Gateway coherence: the vehicle must exist and be bound to a
	// gateway. We read gateway_id from the authoritative vehicles table; a
	// vehicle with a NULL gateway_id cannot host a target ECU. Scan into
	// sql.NullString because gateway_id is nullable (a vehicle may not yet be
	// bound); a NULL is treated as BINDING_INVALID (fail-closed), never an
	// internal error.
	var boundGateway sql.NullString
	err := g.DB.QueryRowContext(ctx, `
SELECT gateway_id FROM vehicles WHERE vehicle_id = ? LIMIT 1`, p.TargetVehicle).Scan(&boundGateway)
	if errors.Is(err, sql.ErrNoRows) {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonBindingInvalid}, nil
	}
	if err != nil {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonUnavailable}, err
	}
	if !boundGateway.Valid || boundGateway.String == "" {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonBindingInvalid}, nil
	}

	// 2+3+4. Target-ECU existence + hardware + version in one authoritative
	// read from the vehicle's on-field ECU inventory.
	var ecuGateway, ecuHardware, ecuVersion, ecuStatus string
	err = g.DB.QueryRowContext(ctx, `
SELECT gateway_id, hardware_profile_sha256, current_version, status
FROM ota_vehicle_ecus
WHERE vehicle_id = ? AND ecu_id = ?
LIMIT 1`, p.TargetVehicle, p.TargetECU).Scan(&ecuGateway, &ecuHardware, &ecuVersion, &ecuStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonTargetUnknown}, nil
	}
	if err != nil {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonUnavailable}, err
	}
	if ecuGateway != boundGateway.String {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonBindingInvalid}, nil
	}
	if ecuStatus != "ACTIVE" {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonTargetUnknown}, nil
	}
	if ecuHardware != p.HardwareProfile {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonHardwareMismatch}, nil
	}
	if ecuVersion != p.FromVersion {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonVersionMismatch}, nil
	}

	// 4b. To-version sanity: cannot bind a no-op upgrade.
	if p.ToVersion == p.FromVersion {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonVersionMismatch}, nil
	}

	// 5. Replay guard: same release already bound to this vehicle+ECU.
	var existing string
	err = g.DB.QueryRowContext(ctx, `
SELECT target_id FROM ota_target_ecus
WHERE release_digest = ? AND target_vehicle = ? AND target_ecu = ?
LIMIT 1`, p.ReleaseDigest, p.TargetVehicle, p.TargetECU).Scan(&existing)
	if err == nil {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonReplayDetected}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonUnavailable}, err
	}

	// Compute the compatibility digest server-side; the client-supplied value
	// (if any) is ignored. This is the frozen canonical binding.
	digest := CompatDigest(p.ReleaseDigest, p.TargetVehicle, p.TargetECU,
		p.HardwareProfile, p.FromVersion, p.ToVersion)

	_, err = g.DB.ExecContext(ctx, `
INSERT INTO ota_target_ecus
	(target_id, release_id, release_digest, supplier_id, target_vehicle, target_ecu,
	 hardware_profile_sha256, from_version, to_version, compatibility_digest, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'BOUND')`,
		p.TargetID, p.ReleaseID, p.ReleaseDigest, p.SupplierID, p.TargetVehicle, p.TargetECU,
		p.HardwareProfile, p.FromVersion, p.ToVersion, digest)
	if err != nil {
		// Duplicate binding (concurrent) -> replay.
		if isDuplicateKeyErr(err) {
			return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonReplayDetected}, nil
		}
		return &ECUTargetBindingResult{Allowed: false, Reason: ECUReasonUnavailable}, err
	}

	return &ECUTargetBindingResult{
		Allowed:             true,
		Reason:              "",
		CompatibilityDigest: digest,
		TargetID:            p.TargetID,
	}, nil
}
