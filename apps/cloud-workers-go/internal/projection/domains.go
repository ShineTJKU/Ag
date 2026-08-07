package projection

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// ProjectionStateTable is the derived per-subject read-model row that mirrors
// the state the previous in-memory stores (identityfoundation store.go,
// legitimacy store.go, virtualkeyv29 memory.go, v2xclosure store.go) maintained
// — but now persisted in MySQL as a pure fold of the accepted chain-event
// stream. It is a query projection, never an authority source. Created by up76.
const ProjectionStateTable = "chain_projection_state"

// foldDerived writes the domain-specific derived row for an accepted event. For
// domains whose projection is a per-subject status/counter (foundation,
// legitimacy, v2x, digitalkey) it upserts the derived state JSON. For domains
// whose read-model is purely the event log (ota, evidence, transition) it only
// keeps the event row (no state table row) — the event log IS their projection.
func (p *Projector) foldDerived(ctx context.Context, e ChainEvent) error {
	state := deriveState(e)
	if state == nil {
		return nil // domain has no derived per-subject state; event row suffices
	}
	payload, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = p.db.ExecContext(ctx,
		`INSERT INTO `+ProjectionStateTable+`
		 (domain, subject_id, derived_state_json, updated_block, tx_hash, updated_at)
		 VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		 ON DUPLICATE KEY UPDATE derived_state_json=VALUES(derived_state_json),
		                         updated_block=VALUES(updated_block),
		                         tx_hash=VALUES(tx_hash),
		                         updated_at=CURRENT_TIMESTAMP`,
		string(e.Domain), e.SubjectID, string(payload), e.Block, e.TransactionHash)
	if err != nil {
		return fmt.Errorf("projection: fold derived %s:%s: %w", e.Domain, e.SubjectID, err)
	}
	return nil
}

// deriveState computes the derived per-subject projection state for a domain.
// It restates the exact fold the prior in-memory stores performed, as the
// production MySQL replacement (spec §96.2 "或者作为其生产替代的接线实现").
func deriveState(e ChainEvent) map[string]interface{} {
	switch e.Domain {
	case DomainFoundation:
		// identityfoundation/store.go: CONTROL_VERIFIED -> KeriVerified.
		switch e.EventType {
		case "CONTROL_VERIFIED":
			return map[string]interface{}{"status": "KERI_VERIFIED"}
		case "CAPABILITY_REVOKED", "REVOCATION":
			return map[string]interface{}{"capability_status": "REVOKED"}
		case "FREEZE":
			return map[string]interface{}{"domain_status": "FROZEN"}
		}
	case DomainV2X:
		// v2xclosure/store.go: trust-feedback/settlement set tier; allocation
		// increments active count.
		switch e.EventType {
		case "V2X_TRUST_FEEDBACK", "V2X_EVENT_SETTLED_FINALIZED":
			if t, ok := parseTierFromPayload(e.Payload); ok {
				return map[string]interface{}{"tier": t}
			}
			return map[string]interface{}{"tier": ""}
		case "V2X_EPOCH_REVOKED":
			return map[string]interface{}{"tier": "FROZEN"}
		case "V2X_ALLOCATION_ISSUED_FINALIZED":
			return map[string]interface{}{"allocation_issued": true}
		}
	case DomainLegitimacy:
		// legitimacy/store.go: SETTLEMENT/RECOVERY mutate subject status.
		switch e.EventType {
		case "SETTLEMENT_RESULT_FINALIZED", "RECOVERY_RESULT", "LEGITIMACY_REVOKED":
			st, _ := parseStatusFromPayload(e.Payload)
			return map[string]interface{}{"legitimacy_status": st}
		}
	case DomainDigitalKey:
		// digitalkeyv29: a grant/lease/settlement event projects registry state.
		return map[string]interface{}{"event_type": e.EventType}
	}
	return nil
}

// parseTierFromPayload recovers the trust tier recorded in a V2X payload.
func parseTierFromPayload(payload []byte) (string, bool) {
	if len(payload) == 0 {
		return "", false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(payload, &m); err != nil {
		return "", false
	}
	t, ok := m["tier"].(string)
	return t, ok && t != ""
}

// parseStatusFromPayload recovers the legitimacy status from a payload.
func parseStatusFromPayload(payload []byte) (string, bool) {
	if len(payload) == 0 {
		return "", false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(payload, &m); err != nil {
		return "", false
	}
	s, ok := m["status"].(string)
	return s, ok
}

// ReadDerivedState returns the derived projection state for a subject (the
// query read path that replaces the in-memory store read). (nil, nil) when the
// subject has no derived state yet.
func (p *Projector) ReadDerivedState(ctx context.Context, d Domain, subject string) (map[string]interface{}, error) {
	var raw string
	err := p.db.QueryRowContext(ctx,
		"SELECT derived_state_json FROM "+ProjectionStateTable+" WHERE domain=? AND subject_id=?",
		string(d), subject).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, err
	}
	return m, nil
}
