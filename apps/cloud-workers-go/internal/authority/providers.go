package authority

import (
    "context"
    "crypto/ed25519"
    "errors"
)

// ErrAuthorityUnavailable is returned by providers when the underlying
// authority (KERI verifier / Besu projection / DB) cannot be reached.
var ErrAuthorityUnavailable = errors.New("authority: authority unavailable")

// KERIProvider resolves the current/historical KERI control key for an AID
// and verifies Ed25519 signatures over message hashes. The M2 implementation
// is an injectable test double; the production wiring consumes the
// internal/keri verifier semantics (DurableKELStore / VerifyEvent) in M4+.
type KERIProvider interface {
    // ControlKeyFor returns the Ed25519 public key controlling aid at kelSeq.
    // In HISTORICAL mode the caller passes the envelope's kel_seq snapshot;
    // in CURRENT mode it passes the live tip.
    ControlKeyFor(ctx context.Context, aid string, kelSeq uint64) (ed25519.PublicKey, error)
    // IsForked reports whether the AID's KEL shows a fork at/above kelSeq.
    IsForked(ctx context.Context, aid string, kelSeq uint64) (bool, error)
    // IsStaleKey reports whether kelSeq is behind the authoritative tip
    // (stale key = current-tip sequence > kelSeq).
    IsStaleKey(ctx context.Context, aid string, kelSeq uint64) (bool, error)
}

// GovernanceProvider evaluates the Besu-projected governance / control
// state (ADR-017 step 5/9). Aligns with internal/controlstate.Status.
type GovernanceProvider interface {
    // ControlState returns the current projected control status for subject.
    ControlState(ctx context.Context, subjectID string) (string, error) // ACTIVE | FORKED | REVOKED | ...
    // CurrentControlEpoch returns the authoritative control epoch.
    CurrentControlEpoch(ctx context.Context, subjectID string) (uint64, error)
}

// BindingProvider validates the vehicle ↔ AID ↔ subject binding (ADR-016 §5).
type BindingProvider interface {
    // ValidateBinding checks that vehicleID is bound to aid and subjectID.
    ValidateBinding(ctx context.Context, vehicleID, aid, subjectID string) (bool, error)
}

// CapabilityProvider evaluates capability existence / revocation / scope.
type CapabilityProvider interface {
    // IsValid reports whether capabilityID exists and is not revoked.
    IsValid(ctx context.Context, capabilityID string) (bool, error)
    // AllowsAction reports whether capabilityID grants action on resource.
    AllowsAction(ctx context.Context, capabilityID, action, resource string) (bool, error)
}

// ProjectionProvider reads the Besu projected authority state (ADR-017 §5,
// telemetry fast path). Aligns with internal/projectioningest semantics.
type ProjectionProvider interface {
    // ProjectedState returns the frozen projected authority state for subject.
    ProjectedState(ctx context.Context, subjectID string) (string, error)
}

// Providers bundles all authority inputs for the Engine.
type Providers struct {
    KERI        KERIProvider
    Governance  GovernanceProvider
    Binding     BindingProvider
    Capability  CapabilityProvider
    Projection  ProjectionProvider
    // ReplayCheck returns false when messageID was already processed
    // (inbox dedup; wired to message_inbox in M3).
    ReplayCheck func(ctx context.Context, messageID string) (bool, error)
}
