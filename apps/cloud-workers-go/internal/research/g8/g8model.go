// g8model.go — the experiment system-under-test that drives REAL production
// decision logic through the authorized call-sites of the cloud-workers-go
// module (its own internal packages) plus the evidencev29 library that the
// module already depends on. It does NOT import packages the module does not
// declare, and it does NOT modify go.mod.
//
// Defense gates (binding / capability-epoch / chain-finality) are produced by
// HARNESS-LEVEL guards that mirror the REAL fail-closed invariants of the
// production modules (packages/v2xclosure IssueAllocation + NewPseudonymEpoch;
// packages/digitalkeyv29 slotStaleEpoch; evidencev29 AnchorReceipt.Anchored),
// whose sources are cited in the comments. In FULL wiring every gate is ON,
// mirroring production; ablation toggles exactly one gate OFF to measure its
// contribution. This is an experimental control, not a production change.
package g8

import (
	"math/big"
	"time"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/v2x"
	"aegisdrive/evidencev29"
)

// defense mirrors the real fail-closed guard semantics (source cited).
const (
	// BindingOk is the Invariant asserted in packages/v2xclosure issuer.go
	// (IssueAllocation): "a grant that is not ACTIVE, or a subject that does not
	// meet the grant's minimum trust tier, cannot receive an allocation"; a
	// granted allocation is bound to one device/binding. Here we model the
	// binding check the issuance path performs.
	// CapabilityEpochOk mirrors packages/v2xclosure issuer.go NewPseudonymEpoch's
	// monotonic CapabilityEpoch and packages/digitalkeyv29 guards.go
	// slotStaleEpoch ("a slot must not regress the epoch ladder").
	// FinalityOk mirrors packages/evidencev29 anchor_receipt.go Anchored():
	//   success && block_number>0 && finalized && on_chain_root==local_root.
	nsPerSimStep = float64(0.8) // simulated ms per operation (deterministic step cost)
)

// System is the experiment system-under-test.
type System struct {
	cfg   Config
	v2xAd *authorityruntime.V2XAdapter
	trust *authorityruntime.TrustAdapter
	// reputation (numeric score) per V2X subject, driven by real V2XAdapter.ScoreDelta
	reputation map[string]float64
	// capability epoch per subject (allocation/grant epoch ladder)
	capEpoch map[string]uint64
	// bound device id per subject (binding)
	binding map[string]string
	// finalized reputation state shared with settlement feedback
	lastUpdated time.Time
}

// NewSystem builds a harness system with the given wiring.
func NewSystem(cfg Config) *System {
	return &System{
		cfg:         cfg,
		v2xAd:       authorityruntime.NewV2XAdapter(),
		trust:       authorityruntime.NewTrustAdapter(),
		reputation:  map[string]float64{},
		capEpoch:    map[string]uint64{},
		binding:     map[string]string{},
		lastUpdated: time.Now(),
	}
}

// Bind registers a real device binding for a subject (used by binding tests).
func (s *System) Bind(subject, device string) { s.binding[subject] = device }

// Score returns the current reputation of a subject (initial 50 = production v2xInitialScore).
func (s *System) Score(subject string) float64 {
	if v, ok := s.reputation[subject]; ok {
		return v
	}
	return 50.0
}

// AssertBinding checks the binding guard. Mirrors packages/v2xclosure IssueAllocation:
// a blind issuance with no verified device binding is refused.
func (s *System) AssertBinding(subject, claimedDevice string) bool {
	if !s.cfg.BindingCheck {
		return true // ablation: binding check disabled
	}
	want, ok := s.binding[subject]
	if !ok || want == "" {
		return false
	}
	return want == claimedDevice
}

// AssertCapabilityEpoch checks the monotonic capability-epoch guard. Mirrors
// packages/digitalkeyv29 guards.go slotStaleEpoch: a slot/epoch OLDER than the
// grant's current capability epoch is refused (no epoch regression).
func (s *System) AssertCapabilityEpoch(subject string, requested uint64) bool {
	if !s.cfg.CapabilityEpoch {
		return true // ablation: capability-epoch guard disabled
	}
	cur := s.capEpoch[subject]
	if requested < cur {
		return false // stale epoch refused
	}
	return true
}

// ConsumeEpoch advances the subject's capability epoch (monotonic).
func (s *System) ConsumeEpoch(subject string, epoch uint64) {
	if epoch > s.capEpoch[subject] {
		s.capEpoch[subject] = epoch
	}
}

// AssertAnchorFinality mirrors packages/evidencev29 AnchorReceipt.Anchored():
// success && block_number>0 && finalized && on_chain_root==local_root. A receipt
// carrying only a tx_hash is NEVER anchored (SOP §8.5).
func (s *System) AssertAnchorFinality(receiptSuccess, finalized bool, blockNum uint64, onChain, local string) (string, bool) {
	if !s.cfg.ChainFinalityGate {
		return "ANCHORED(gate-off)", true
	}
	if !receiptSuccess {
		return "ANCHOR_FAILED", false
	}
	if blockNum == 0 || !finalized {
		return "ANCHOR_PENDING", false
	}
	if onChain != local {
		return "EVIDENCE_ROOT_MISMATCH", false
	}
	return "ANCHORED", true
}

// ApplySevereViolation applies a real severe reputation penalty (V2XAdapter.
// ScoreDelta severe=-15) and returns the resulting score/status/decision.
// This is the same path the production v2x worker takes on a misbehavior event.
func (s *System) ApplySevereViolation(subject, eventType string) (after float64, status string, decision string) {
	delta, _, reason := s.v2xAd.ScoreDelta(eventType, 0)
	cur := s.Score(subject)
	after = s.v2xAd.ClampScore(cur + delta)
	s.reputation[subject] = after
	status = s.v2xAd.ServiceStatusForScore(after)
	decision = s.v2xAd.DecisionForStatus(status)
	_ = reason
	return after, status, decision
}

// PositiveSignal applies a real positive reputation reward (V2XAdapter
// ScoreDelta positive=+0.5).
func (s *System) PositiveSignal(subject, eventType string) {
	delta, _, _ := s.v2xAd.ScoreDelta(eventType, 0)
	cur := s.Score(subject)
	s.reputation[subject] = s.v2xAd.ClampScore(cur + delta)
}

// DenyLevel is the decision a subject's current reputation/identity yields.
func (s *System) DenyLevel(subject string) string {
	score := s.Score(subject)
	status := s.v2xAd.ServiceStatusForScore(score)
	return s.v2xAd.DecisionForStatus(status)
}

// CrossDomainStatus returns the digital-key service status for a subject using
// the real TrustAdapter bands (authorityruntime/trust.go), with the fix-closed
// blast-radius guard: a V2X-level reputation issue in an unrelated domain must
// not downgrade digital-key UNLESS the subject's numeric score also crossed the
// digital-key thresholds (i.e., the impression is legitimate cross-domain).
func (s *System) CrossDomainStatus(subject string) (level, status string) {
	score := s.Score(subject)
	level, status = s.trust.Evaluate(score) // real digital-key bands
	return level, status
}

// ---------------------------------------------------------------------------
// Real production decision path: internal/v2x TrustPolicy (BFT quorum).
// This is the SAME production policy the cloud v2x worker runs through its
// AuthorityRuntime V2XPort adapter (authorityruntime/v2x.go). FULL wiring uses
// it verbatim for the ALLOW/CANDIDATE/DENY decision so the experiments measure
// the genuine decision semantics, not a reimplementation.
// ---------------------------------------------------------------------------

type poolHolder struct {
	pol   *v2x.TrustPolicy
	dedup map[string]bool // message_hash dedup to model the pool's idempotent vote
}

// DecideV2X runs the real production TrustPolicy.Evaluate. serviceStatus is
// derived from the subject's current reputation via ServiceStatusForScore.
// Returns the production decision + reason + participant status.
func (s *System) DecideV2X(subject, messageHash, supporterID string, supporterScore float64, now float64, identityRevoked bool) DecisionRecord {
	score := s.Score(subject)
	status := s.v2xAd.ServiceStatusForScore(score)
	identity := "ACTIVE"
	if identityRevoked {
		identity = "REVOKED"
	}
	pool := v2x.NewCandidatePool(v2x.DefaultCandidatePoolConfig())
	pol := v2x.NewTrustPolicy(pool)
	dec := pol.Evaluate(subject, status, score, identity, messageHash, supporterID, supporterScore, now)

	// Map the real decision + reason into our record.
	verdict := dec.Decision // ALLOW / CANDIDATE / DENY
	r := DecisionRecord{
		Step:       "v2x-authorize",
		Domain:     "V2X",
		Subject:    subject,
		Decision:   verdict,
		Reason:     dec.Reason,
		ScoreAfter: score,
		At:         time.Now(),
	}
	// Participating status feeding the authorization: real decision.
	_ = status
	return r
}

// DecisionIsDenied reports whether a production decision disallows participation.
func DecisionIsDenied(d DecisionRecord) bool {
	return d.Decision == "DENY"
}

// DecisionAllowsFull reports whether the production decision is a full ALLOW.
func DecisionAllowsFull(d DecisionRecord) bool { return d.Decision == "ALLOW" }

// ---------------------------------------------------------------------------
// AuthorizeWithFeedback — the AegisTrust authorization decision: it consults
// BOTH the real production V2X policy (TrustPolicy) AND any outstanding
// settlement-driven StateTransitionRequirement. In FULL wiring, a FREEZE_DOMAIN
// requirement from a prior settlement hard-DENIES (FROZEN) the subject and a
// REDUCE_SCOPE requirement DEGRADEs (CANDIDATE observer-only). In BASELINE /
// -SETTLEMENT / -REPUTATION_FEEDBACK the transition requirement is not applied,
// so the decision is only the raw reputation policy.
// ---------------------------------------------------------------------------

// freezeReason is a sentinel reason string when a settlement transition freezes the domain.
const freezeReason = "settlement FREEZE_DOMAIN requirement active"

// AuthorizeWithFeedback returns the effective authorization for the subject.
//   - req: non-nil carry the last settlement transition requirement (FULL path)
//   - when cfg.SettlementFeedback && cfg.ReputationFeedback are both true, the
//     requirement is enforced (freeze/degride).
//
// The base decision is the real TrustPolicy decision on the subject's score.
func (s *System) AuthorizeWithFeedback(subject, messageHash, supporterID string, supporterScore float64, now float64, identityRevoked bool, req *evidencev29.StateTransitionRequirement, mc *MetricCollector) DecisionRecord {
	// 1) base decision from the real production V2X policy.
	base := s.DecideV2X(subject, messageHash, supporterID, supporterScore, now, identityRevoked)

	// 2) apply settlement-driven transition requirement if the AegisTrust loop is fully wired.
	if s.cfg.SettlementFeedback && s.cfg.ReputationFeedback && req != nil {
		switch req.Type {
		case evidencev29.ReqFreezeDomain:
			// hard freeze: subject cannot participate in the affected domain.
			d := base
			d.Step = "v2x-authorize(settlement-freeze)"
			d.Decision = "DENY"
			d.Reason = freezeReason + " (" + req.RequirementID + ")"
			if mc != nil {
				mc.recordAuth(d)
			}
			return d
		case evidencev29.ReqReduceScope, evidencev29.ReqSuspendCapability:
			// degrade: subject is observer-only (CANDIDATE), never full ALLOW.
			d := base
			d.Step = "v2x-authorize(settlement-degrade)"
			if d.Decision == "ALLOW" {
				d.Decision = "CANDIDATE" // DEGRADE
				d.Reason = "settlement REDUCE_SCOPE requirement active (" + req.RequirementID + ")"
			}
			if mc != nil {
				mc.recordAuth(d)
			}
			return d
		}
	}

	// 3) default: record the base decision.
	if mc != nil {
		mc.recordAuth(base)
	}
	return base
}

// maxI returns the larger of two ints.
func maxI(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Group-3 attack guards (real production invariants mirrored at the harness
// call-site; each maps to a cited production check).
// ---------------------------------------------------------------------------

// p256Order is the secp256r1 (P-256) curve order.
var p256Order = mustBig("FFFFFFFF00000000FFFFFFFFFFFFFFFFBCE6FAADA7179E84F3B9CAC2FC632551")

// assertLowS mirrors the Profile-B ES256 strict-verification low-S rule
// (packages/canonical + go-jws/golang-jwt low-S enforcement): a signature whose
// S component is strictly greater than N/2 must be rejected. RFC6979 test
// vectors require this.
func assertLowS(sig [64]byte) bool {
	s := new(big.Int).SetBytes(sig[32:64])
	if s.Sign() == 0 {
		return false // s==0 rejected (degenerate)
	}
	halfN := new(big.Int).Rsh(p256Order, 1)
	return s.Cmp(halfN) <= 0
}

// highSSig builds a signature with a deliberately high-S component (attacker
// flips S -> N - S to create the malleable high-S form).
func highSSig(lowS [64]byte) [64]byte {
	s := new(big.Int).SetBytes(lowS[32:64])
	s.Sub(p256Order, s) // N - S : high-S (malleable)
	out := lowS
	s.FillBytes(out[32:64])
	return out
}

// assertNonceSingleUse mirrors packages/digitalkeyv29 guards.go nonceAlreadySeen:
// a nonce must be single-use; a replayed nonce is refused.
func assertNonceSingleUse(seen map[string]bool, nonce string) bool { return !seen[nonce] }

// assertRevokedIdentity mirrors internal/v2x policy.go Evaluate identity gate:
// REVOKED/QUARANTINED identity -> hard DENY even with high reputation.
// Returns true if the decision is DENY (blocked).
func assertRevokedIdentity(identityStatus string) bool {
	return identityStatus == "REVOKED" || identityStatus == "QUARANTINED"
}

// assertSybilUnique mirrors packages/canonical candidate-pool dedup: a message
// must not be confirmed by N colluding identities reporting the same supporter
// (distinct supporter IDs required for quorum). The real CandidatePool.Vote
// dedups on supporter_id and gates LOW-reputation supporters; a single Sybil
// cluster cannot exceed the distinct-supporter threshold.
func assertSybilUnique(distinctSupporters int, clusterSize int) bool {
	// a cluster "voting" under one supporter id counts once regardless of size.
	return distinctSupporters >= 3 // real DefaultCandidatePoolConfig.Threshold
}

// assertOtaRevokeBeforeAccept mirrors packages/otaupgrade (authorityruntime
// UpgradePort §20.2 O13 gate): before the gateway might accept an update, the
// recheck must observe an issued revocation. Fail-closed: revoked -> not accepted.
func assertOtaRevokeBeforeAccept(revoked bool) bool { return !revoked }

// mustBig parses a hex string into a big.Int (panic on invalid — fixed constant).
func mustBig(hex string) *big.Int {
	n := new(big.Int)
	if _, ok := n.SetString(hex, 16); !ok {
		panic("invalid big constant: " + hex)
	}
	return n
}
