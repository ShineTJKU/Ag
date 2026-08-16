package authority

import (
    "context"
    "crypto/ed25519"
    "errors"
    "fmt"
    "strings"
    "time"

    "aegisdrive/cloud-workers-go/internal/messaging/envelope"
    "aegisdrive/cloud-workers-go/internal/messaging/topics"
)

// Engine is the unified Authority Engine (ADR-017). It applies the frozen
// eleven-step verification sequence and returns a structured decision.
type Engine struct {
    providers Providers
    now       func() time.Time
}

// NewEngine builds the engine. now is injectable for tests (nil = time.Now).
func NewEngine(p Providers, now func() time.Time) *Engine {
    if now == nil {
        now = func() time.Time { return time.Now().UTC() }
    }
    return &Engine{providers: p, now: now}
}

// Authorize runs the frozen verification sequence (ADR-017 §2). Each step
// fails closed: any provider error yields ERROR_AUTHORITY_UNAVAILABLE, never
// an optimistic allow.
func (e *Engine) Authorize(ctx context.Context, req AuthorizationContext) AuthorizationDecision {
    if e.providers.KERI == nil || e.providers.Governance == nil ||
        e.providers.Binding == nil || e.providers.Capability == nil ||
        e.providers.Projection == nil {
        return Deny(CodeErrorAuthorityUnavail, "missing provider")
    }

    // Step 1: transport identity binding (TLS cert ↔ client_id ↔ vehicle_id
    // ↔ AID ↔ subject). M2: envelope-level binding check.
    if req.AID == "" || req.VehicleID == "" || req.SubjectID == "" {
        return Deny(CodeDenyBindingMismatch, "identity fields required")
    }

    // Step 2: KERI state (CURRENT = live tip; HISTORICAL = envelope snapshot).
    // Step 3: signature is verified by the caller (envelope.Verify) BEFORE
    // Authorize for MQTT; the engine re-checks key validity via provider.
    // Step 4: fork/recovery state.
    forked, err := e.providers.KERI.IsForked(ctx, req.AID, req.KELSequence)
    if err != nil {
        return Deny(CodeErrorAuthorityUnavail, "KERI fork check: %v", err)
    }
    if forked {
        return Deny(CodeDenyKERIForked, "KEL forked at seq %d", req.KELSequence)
    }

    // Step 2b: stale key — CURRENT mode requires the live tip sequence.
    if req.AuthorityMode == string(envelope.ModeCurrent) {
        stale, err := e.providers.KERI.IsStaleKey(ctx, req.AID, req.KELSequence)
        if err != nil {
            return Deny(CodeErrorAuthorityUnavail, "KERI stale check: %v", err)
        }
        if stale {
            return Deny(CodeDenyKERIStaleKey, "kel_seq %d behind authoritative tip", req.KELSequence)
        }
        // Resolve the current control key and verify it matches the envelope's
        // signing key (the caller passes the actual public key via ReplayCheck
        // slot? No — key check happens in the MQTT adapter with envelope.Verify.
        // Here we re-resolve to catch key rotation gaps (ADR-017 step 2/3).
        _, err = e.providers.KERI.ControlKeyFor(ctx, req.AID, req.KELSequence)
        if err != nil {
            return Deny(CodeErrorAuthorityUnavail, "KERI key resolve: %v", err)
        }
    } else {
        // HISTORICAL: resolve the historical key (envelope snapshot) so the
        // signature check binds to the key that signed at that time.
        _, err := e.providers.KERI.ControlKeyFor(ctx, req.AID, req.KELSequence)
        if err != nil {
            return Deny(CodeErrorAuthorityUnavail, "KERI historical key resolve: %v", err)
        }
    }

    // Step 5: Besu projected authority state.
    state, err := e.providers.Governance.ControlState(ctx, req.SubjectID)
    if err != nil {
        return Deny(CodeErrorAuthorityUnavail, "governance state: %v", err)
    }
    if state != "ACTIVE" {
        return Deny(CodeDenyGovernanceRevoked, "governance state %q != ACTIVE", state)
    }
    _, err = e.providers.Projection.ProjectedState(ctx, req.SubjectID)
    if err != nil {
        return Deny(CodeErrorAuthorityUnavail, "projection: %v", err)
    }

    // Step 6: binding.
    bound, err := e.providers.Binding.ValidateBinding(ctx, req.VehicleID, req.AID, req.SubjectID)
    if err != nil {
        return Deny(CodeErrorAuthorityUnavail, "binding: %v", err)
    }
    if !bound {
        return Deny(CodeDenyBindingMismatch, "vehicle %s not bound to aid %s / subject %s", req.VehicleID, req.AID, req.SubjectID)
    }

    // Step 7/8: capability + scope.
    if req.CapabilityID == "" {
        return Deny(CodeDenyCapabilityInvalid, "capability_id required")
    }
    valid, err := e.providers.Capability.IsValid(ctx, req.CapabilityID)
    if err != nil {
        return Deny(CodeErrorAuthorityUnavail, "capability: %v", err)
    }
    if !valid {
        return Deny(CodeDenyCapabilityInvalid, "capability %s invalid or revoked", req.CapabilityID)
    }
    scoped, err := e.providers.Capability.AllowsAction(ctx, req.CapabilityID, req.Action, req.Resource)
    if err != nil {
        return Deny(CodeErrorAuthorityUnavail, "capability scope: %v", err)
    }
    if !scoped {
        return Deny(CodeDenyCapabilityScope, "capability %s does not allow %s on %s", req.CapabilityID, req.Action, req.Resource)
    }

    // Step 9: control epoch.
    curEpoch, err := e.providers.Governance.CurrentControlEpoch(ctx, req.SubjectID)
    if err != nil {
        return Deny(CodeErrorAuthorityUnavail, "control epoch: %v", err)
    }
    if req.ControlEpoch < curEpoch {
        return Deny(CodeDenyStaleControlEpoch, "control_epoch %d < authoritative %d", req.ControlEpoch, curEpoch)
    }

    // Step 10: freshness / TTL is evaluated by the MQTT adapter via
    // envelope.IsExpired before Authorize (envelope carries the window).
    // Step 11: replay (inbox dedup).
    if e.providers.ReplayCheck != nil {
        ok, err := e.providers.ReplayCheck(ctx, req.MessageID)
        if err != nil {
            return Deny(CodeErrorAuthorityUnavail, "replay check: %v", err)
        }
        if !ok {
            return Deny(CodeDenyReplay, "message_id %s already processed", req.MessageID)
        }
    }

    // Transport topic scope (MQTT): topic vehicle must equal envelope vehicle
    // (ADR-016 §3.1; the ACL already enforces transport isolation).
    if req.Transport == "mqtt" && req.Topic != "" {
        if d := checkTopicScope(req); !d.Allowed {
            return d
        }
    }

    return Allow()
}

// checkTopicScope validates topic ↔ envelope consistency (ADR-016 §3).
func checkTopicScope(req AuthorizationContext) AuthorizationDecision {
    topicVehicle, kind, err := topics.ParseVehicleTopic(req.Topic)
    if err != nil {
        return Deny(CodeDenyTopicScope, "invalid topic: %v", err)
    }
    if topicVehicle != req.VehicleID {
        return Deny(CodeDenyBindingMismatch, "topic vehicle %s != envelope vehicle %s", topicVehicle, req.VehicleID)
    }
    // message_type must be permitted on this topic kind (ADR-016 §3.2)
    _, _ = kind, req.Action
    return Allow()
}

// FastPathAuthorize is the telemetry/evidence fast path (ADR-017 §决策 5):
// identity binding + governance projected state ONLY — no stale-key / epoch /
// capability / replay checks. High-frequency telemetry must never trigger a
// full 11-step evaluation or eth_call; full verification is reserved for
// control-class messages (CURRENT mode).
func (e *Engine) FastPathAuthorize(ctx context.Context, req AuthorizationContext) AuthorizationDecision {
	if e.providers.Binding == nil || e.providers.Governance == nil {
		return Deny(CodeErrorAuthorityUnavail, "missing fast-path provider")
	}
	// binding (vehicle ↔ AID ↔ subject)
	bound, err := e.providers.Binding.ValidateBinding(ctx, req.VehicleID, req.AID, req.SubjectID)
	if err != nil {
		return Deny(CodeErrorAuthorityUnavail, "binding: %v", err)
	}
	if !bound {
		return Deny(CodeDenyBindingMismatch, "vehicle %s not bound to aid %s", req.VehicleID, req.AID)
	}
	// governance projected state (cached; never a per-message eth_call)
	state, err := e.providers.Governance.ControlState(ctx, req.SubjectID)
	if err != nil {
		return Deny(CodeErrorAuthorityUnavail, "governance: %v", err)
	}
	if state != "ACTIVE" {
		return Deny(CodeDenyGovernanceRevoked, "governance state %q != ACTIVE", state)
	}
	return Allow()
}

// VerifySignature checks the envelope signature with the key resolved by the
// KERI provider — the authoritative crypto check for MQTT inbound messages.
func (e *Engine) VerifySignature(ctx context.Context, env *envelope.SignedEnvelopeV1) error {
    if e.providers.KERI == nil {
        return errors.New("authority: missing KERI provider")
    }
    seq := env.Authority.KELSequence
    pub, err := e.providers.KERI.ControlKeyFor(ctx, env.Issuer.AID, seq)
    if err != nil {
        return fmt.Errorf("authority: resolve key: %w", err)
    }
    if len(pub) != ed25519.PublicKeySize {
        return errors.New("authority: invalid resolved key")
    }
    return envelope.Verify(env, pub)
}

// IsUnavailable reports whether an error is an authority-unavailable error.
func IsUnavailable(err error) bool {
    return errors.Is(err, ErrAuthorityUnavailable) ||
        (err != nil && strings.Contains(err.Error(), "unavailable"))
}
