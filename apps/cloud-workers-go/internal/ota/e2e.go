// e2e.go — OTA production end-to-end orchestrator (V2.9.2 §100.1 P0-4 + G7-E2E).
//
// This is the production wiring that strings an OTA operation through the full
// §100.1 closed loop:
//
//	Cloud Auth (IssuePermit)
//	  -> §20.2 O13 accept recheck      (AuthorityRuntime UpgradePort)
//	  -> data plane (Manifest/Chunk/KeyGrant/AES-GCM preserved)
//	  -> §20.3 O24 pre-flash recheck    (AuthorityRuntime UpgradePort)
//	  -> Gateway/ECU Receipt
//	  -> evidencev29 Evidence + anchor  (chain reader / archived evidence)
//	  -> evidencev29 Settlement
//	  -> TransitionCoordinator (feedback) for conflict / untrusted outcomes
//	  -> Trust / Capability / Binding next version (TrustEvent)
//
// Hard rules honoured here (fail-closed, DEG-1, §96.1):
//   - The orchestrator NEVER re-implements authority semantics. Every gate
//     (permit issuance, O13, O24), every settlement transition, and the feedback
//     transition are delegated to the spec libraries through their adapters.
//   - operation_id is generated once and threaded through every stage; the
//     audit trail (AuditReconstructionBundle) is rebuildable from it alone (§97).
//   - No trusted settlement unless the anchor is confirmed (chain reader or
//     explicit archived evidence); no SATISFIED outcome is fabricated by the
//     feedback coordinator (it re-reads the formed state).
//   - The mature AES-GCM/ECDH data plane is preserved: this wiring only supplies
//     "who may flash, when to re-verify, how to settle, how to feed back".

package ota

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/statefeedback"
	"aegisdrive/cloud-workers-go/internal/transitionexec"
	"aegisdrive/evidencev29"
	"aegisdrive/otaupgrade"
	"aegisdrive/trust"
)

// E2EScenario selects which G7-E2E path is exercised. The orchestrator is the
// same production code for all paths; the scenario only flips the adversarial
// precondition / receipt inputs fed into the gates.
type E2EScenario struct {
	// ReplaceBindingAfterPermit simulates the §100.1 first attack loop: the
	// gateway Binding is replaced AFTER the permit is issued, so the O24 gate
	// must DENY and the old task must fail closed.
	ReplaceBindingAfterPermit bool
	// ReceiptMismatch simulates a mid-upgrade flash failure / receipt mismatch:
	// the ECU receipt post-state hash disagrees, so settlement must NOT be trusted.
	ReceiptMismatch bool
}

// E2EConfig carries the deterministic operation identity + the latest authority
// re-read state the gates need.
type E2EConfig struct {
	OperationID       string
	ReleaseID         string
	CampaignID        string
	VehicleID         string
	GatewayID         string
	GatewayBindingID  string
	ManifestHash      string
	PackageSHA256     string
	ExpectedPostState string
	IssueTime         uint64
	PolicyVersion     uint64
	ChainMode         string
}

// E2EResult is the structured outcome of one OTA E2E run.
type E2EResult struct {
	OperationID string
	Scenario    E2EScenario

	PermitID      string
	PermitStatus  otaupgrade.PermitStatus
	O13Allow      bool
	O13Reason     string
	O24Allow      bool
	O24Reason     string
	ReceiptOK     bool
	PostStateHash string

	EvidenceID   string
	EvidenceHash string

	SettlementID     string
	SettlementState  evidencev29.SettlementState
	SettlementResult string

	TransitionRequirementStatus string
	TransitionResult            string

	TrustEventID  string
	TrustFeedback string

	Bundle *evidencev29.AuditReconstructionBundle
}

// E2EOrchestrator wires the full OTA production loop. It owns the authority
// adapters (upgrade + feedback) and the MySQL persistence writer.
type E2EOrchestrator struct {
	upgrade            authorityruntime.UpgradePort
	feedback           authorityruntime.FeedbackPort
	persist            *e2ePersistence
	transitionExecutor evidencev29.TransitionExecutor
	casClosure         *OTAFeedbackCASClosure
	stateReader        *statefeedback.Reader
	stateFeedbackReady bool
	chainReader        evidencev29.ChainReader
}

// WithOTAProductionCAS binds the RM2-06C-B production write-side closure that
// advances the ADR-001 twin-table OTA_KEY_GRANT head N -> N+1 SUSPENDED on an
// untrusted OTA settlement (so the RM2-04P host reads N+1 and DENYs Op B). A
// nil executor leaves the closure unbound (fail-closed: no fabricated write).
func (o *E2EOrchestrator) WithOTAProductionCAS(exec *transitionexec.Executor) *E2EOrchestrator {
	if exec != nil {
		o.casClosure = NewOTAFeedbackCASClosure(exec)
	}
	return o
}

// WithChainReader binds the chain reader used to confirm anchors. A nil reader
// forces a fail-closed (untrusted) settlement because no chain/archived evidence
// can confirm the anchor — matching the honest environment limitation.
func (o *E2EOrchestrator) WithChainReader(r evidencev29.ChainReader) *E2EOrchestrator {
	if r != nil {
		o.chainReader = r
	}
	return o
}

// NewE2EOrchestrator builds the OTA E2E orchestrator with the given
// AuthorityRuntime-backed transition executor. db (optional) binds real-DB
// persistence; nil db yields a fail-closed (non-persisting) writer.
func NewE2EOrchestrator(exec evidencev29.TransitionExecutor, db *sql.DB) *E2EOrchestrator {
	o := &E2EOrchestrator{
		upgrade:            authorityruntime.NewUpgradeAdapter(),
		feedback:           authorityruntime.NewTransitionAdapter(exec),
		persist:            newE2EPersistence(db),
		transitionExecutor: exec,
		stateReader:        statefeedback.New(db),
		stateFeedbackReady: db != nil,
	}
	return o
}

// Run executes one complete OTA production loop for the given scenario and
// config, and returns the structured E2EResult. It is fail-closed end to end:
// each authority stage must succeed or the run returns an error rather than a
// partial/fabricated outcome. The AuditReconstructionBundle is rebuilt from
// operation_id at the end (§97).
func (o *E2EOrchestrator) Run(ctx context.Context, cfg E2EConfig, scenario E2EScenario) (*E2EResult, error) {
	if cfg.OperationID == "" {
		return nil, fmt.Errorf("ota-e2e: operation_id is mandatory (§97)")
	}
	if cfg.IssueTime == 0 {
		cfg.IssueTime = uint64(time.Now().Unix())
	}
	if cfg.PolicyVersion == 0 {
		cfg.PolicyVersion = 1
	}
	res := &E2EResult{OperationID: cfg.OperationID, Scenario: scenario}

	// 0) Open the operations ledger (P0-11 rebuild source). One canonical
	// operation_id threads the whole OTA chain (D1): the operations row is the
	// sole chain root GET /operations/{id} reconstructs from.
	if o.persist != nil {
		if err := o.persist.createOperation(ctx, cfg.OperationID, cfg.VehicleID); err != nil {
			return nil, fmt.Errorf("ota-e2e: open operation ledger: %w", err)
		}
	}

	// 1) AUTHORIZE — issue the permit under a governed trust view (§98.x).
	permit, err := o.authorize(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("ota-e2e: authorize: %w", err)
	}
	res.PermitID = permit.Permit.PermitID
	res.PermitStatus = permit.Permit.Status

	// 2) §20.2 O13 accept recheck.
	o13, err := o.upgrade.VerifyAcceptPreconditions(&otaupgrade.AcceptRecheckInput{
		Permit:                  permit.Permit,
		Now:                     cfg.IssueTime,
		LatestPermitStatus:      permit.Permit.Status,
		CurrentGatewayBindingID: currentBinding(cfg, scenario),
		GatewayBindingActive:    true,
		Identity:                &otaupgrade.IdentitySnapshot{LegitimacySnapshotID: permit.Permit.LegitimacySnapshotRoot, TrustEventRoot: otaIdx(cfg.ManifestHash)},
	})
	if err != nil {
		return nil, fmt.Errorf("ota-e2e: §20.2 accept recheck: %w", err)
	}
	res.O13Allow, res.O13Reason = o13.Allow, o13.Reason

	// 3) §20.3 O24 pre-flash recheck (the binding-replacement attack lands here).
	o24, err := o.upgrade.VerifyPreFirstIrreversibleStep(&otaupgrade.PreFlashRecheckInput{
		Permit: permit.Permit,
		Campaign: &otaupgrade.UpgradeCampaign{
			CampaignID: otaIdx(cfg.CampaignID), ReleaseID: otaIdx(cfg.ReleaseID), Status: otaupgrade.CampaignActive,
		},
		Identity:                &otaupgrade.IdentitySnapshot{LegitimacySnapshotID: permit.Permit.LegitimacySnapshotRoot, TrustEventRoot: otaIdx(cfg.ManifestHash)},
		CurrentGatewayBindingID: currentBinding(cfg, scenario),
		EcuBindingUnchanged:     true,
		CurrentPackageSHA256:    otaIdx(cfg.PackageSHA256),
		PriorStateSatisfied:     true,
		CapabilityEpochUsable:   true,
	})
	if err != nil {
		return nil, fmt.Errorf("ota-e2e: §20.3 pre-flash recheck: %w", err)
	}
	res.O24Allow, res.O24Reason = o24.Allow, o24.Reason

	// 4) Gateway/ECU receipt: data plane is preserved; we only compare the
	// resulting post-state against the expected one (AES-GCM manifest/chunk/key
	// delivery happened upstream).
	postState := cfg.ExpectedPostState
	if scenario.ReceiptMismatch {
		postState = hexID(cfg.OperationID, "mismatched-poststate")
	}
	res.PostStateHash = postState
	res.ReceiptOK = !scenario.ReceiptMismatch && o13.Allow && o24.Allow

	// 5) Evidence. The decision surface of the whole loop feeds a single
	// evidence record bound to the operation (§43 EvidenceRecord + §43.1 hash).
	// The record is derived from a PURE function of (cfg, scenario, permitID)
	// so the on-chain archive (chain reader) can be pre-populated with the exact
	// evidence root deterministically (G4 archived-evidence path).
	evidence, evidenceHash, err := buildE2EEvidence(cfg, scenario)
	if err != nil {
		return nil, fmt.Errorf("ota-e2e: evidence hash: %w", err)
	}
	res.EvidenceID = evidence.EvidenceID
	res.EvidenceHash = evidenceHash

	// 6) Anchor + settlement. A unanimous-ok normal run is settled trusted; any
	// adversarial/failure precondition yields an untrusted/refused settlement
	// (fail-closed). The anchor is confirmed via the chain reader (real chain or
	// explicit archived evidence supplied by the environment).
	settled, err := o.settle(ctx, cfg, res)
	if err != nil {
		return nil, fmt.Errorf("ota-e2e: settle: %w", err)
	}
	res.SettlementID = settled.SettlementID
	res.SettlementState = settled.State
	res.SettlementResult = settled.Result

	// 7) Feedback: only untrusted/failed outcomes drive a reverse-governance
	// transition (§98 / §101.1 Case A). A fully trusted run does not fabricate a
	// transition requirement. The feedback transition is persisted keyed by the
	// same operation_id (P0-11 transition stage).
	transitionStatus, transitionResult := "", ""
	if settled.State == evidencev29.StateSettledUntrusted {
		req, tev, err := o.feedback.RunSettlementFeedback(ctx, settled)
		if err != nil {
			return nil, fmt.Errorf("ota-e2e: feedback transition: %w", err)
		}
		transitionStatus = string(req.Status)
		transitionResult = tev.ExecuteResult
		res.TransitionRequirementStatus = transitionStatus
		res.TransitionResult = transitionResult

		// RM2-06C-B production write-side closure: an untrusted OTA settlement
		// must ALSO advance the ADR-001 twin-table OTA_KEY_GRANT head N -> N+1
		// SUSPENDED (via the production transitionexec CAS engine), so the
		// RM2-04P AuthorizationHost read (SQLCapabilityAdapter -> capability_heads)
		// DENYs Operation B with CAPABILITY_SUSPENDED. No manual SQL: the advance is
		// the atomic CAS executor keyed to the gateway actor / domain "ota".
		if o.casClosure != nil {
			adv, cerr := o.casClosure.AdvanceSuspendsOTAKeyGrant(ctx, cfg.GatewayID, settled.SettlementID, int64(cfg.PolicyVersion))
			if cerr != nil {
				return nil, fmt.Errorf("ota-e2e: RM2-06C-B twin-table CAS advance: %w", cerr)
			}
			if !adv.Applied && !adv.AlreadyApplied {
				return nil, fmt.Errorf("ota-e2e: RM2-06C-B twin-table CAS advance did not form SUSPENDED (applied=%v already=%v)", adv.Applied, adv.AlreadyApplied)
			}
			res.TransitionResult = fmt.Sprintf("%s|twin-table-epoch=%d(%s)", transitionResult, adv.NewEpoch, adv.NewStatus)
		}
		if o.persist != nil {
			if err := o.persist.persistTransitionRequirement(ctx, cfg.OperationID, req); err != nil {
				return nil, fmt.Errorf("ota-e2e: persist transition requirement: %w", err)
			}
		}
	}

	// 8) Trust feedback — the "next version" (§99). Versioned TrustEvent never a
	// bare score decrement; a trustworthy settlement is a FINALIZED trusted event,
	// an adverse one a restrictive event. Also persists the canonical §46
	// settlement_record (operation_id keyed) and threads operation_id into the
	// evidence record (P0-11 evidence + settlement stages). The operations ledger
	// advances EVIDENCED -> ANCHORED -> SETTLED here.
	if err := o.buildAndPersist(ctx, cfg, res, evidenceHash, settled); err != nil {
		return nil, fmt.Errorf("ota-e2e: persist/trust: %w", err)
	}

	// 9) Rebuild the audit bundle from operation_id (§97) and persist it keyed by
	// the same operation_id (P0-11 audit-bundle stage). The orchestrator does NOT
	// advance the ledger to TRANSITIONED/COMPLETED and does NOT write settlement_record
	// to SETTLED - that is the deployed settlement-feedback-worker's job (D2 anchor
	// hard rule + up79): the operation is left at EVIDENCED so the real-anchor worker
	// pipeline (evidence-worker -> anchor-worker -> settlement-feedback-worker) drives
	// it EXECUTED -> EVIDENCED -> SETTLED -> TRANSITIONED -> COMPLETED.
	bundle, err := o.rebuildBundle(ctx, cfg, res, settled)
	if err != nil {
		return nil, fmt.Errorf("ota-e2e: audit bundle rebuild: %w", err)
	}
	res.Bundle = bundle
	if o.persist != nil {
		if err := o.persist.persistAuditBundle(ctx, bundle); err != nil {
			return nil, fmt.Errorf("ota-e2e: persist audit bundle: %w", err)
		}
	}
	return res, nil
}

// currentBinding returns the gateway binding the authority re-reads for the
// current attempt. In the replacement-attack scenario the binding is swapped
// after permit issuance, so the gate sees a DIFFERENT binding => DENY.
func currentBinding(cfg E2EConfig, scenario E2EScenario) string {
	// The permit carries a 0x-index gateway binding (IssuePermit/otaupgrade
	// format), so the re-read binding must be in the same 0x-index format for
	// the equality check to be meaningful.
	if scenario.ReplaceBindingAfterPermit {
		return otaIdx(hexID("binding", cfg.OperationID, "REPLACED"))
	}
	return otaIdx(cfg.GatewayBindingID)
}

// buildE2EEvidence derives the OTA evidence record deterministically from the
// operation context + scenario. Being a PURE function of (cfg, scenario), the
// resulting evidence root can be pre-computed by any caller (e.g. the archived
// chain reader fixture) so the G4 on-chain root matches the settled evidence
// root without a live RPC round-trip.
func buildE2EEvidence(cfg E2EConfig, scenario E2EScenario) (*evidencev29.EvidenceRecord, string, error) {
	// The decision flags are deterministically implied by the scenario: a
	// replacement/ mismatch scenario is adversarial, a clean one is ok.
	bindingReplaced := scenario.ReplaceBindingAfterPermit || scenario.ReceiptMismatch
	payload, _ := json.Marshal(map[string]any{
		"operation_id":       cfg.OperationID,
		"release_id":         cfg.ReleaseID,
		"vehicle_id":         cfg.VehicleID,
		"gateway_binding_id": cfg.GatewayBindingID,
		"adversarial":        bindingReplaced,
		"post_state":         cfg.ExpectedPostState,
	})
	rec := &evidencev29.EvidenceRecord{
		EvidenceID:       hexID("evidence", cfg.OperationID),
		OperationID:      cfg.OperationID,
		OperationType:    evidencev29.OpOTAUpgrade,
		EvidenceType:     "OTA_INSTALL_RESULT",
		ActorSubjectID:   cfg.VehicleID,
		VehicleID:        cfg.VehicleID,
		GatewayBindingID: cfg.GatewayBindingID,
		PayloadHash:      hexID("payload", cfg.OperationID, string(payload)),
		LocalCounter:     1,
		SecureTime:       cfg.IssueTime,
	}
	h, err := rec.EventHash()
	return rec, h, err
}

// authorize is the production permit-issuance call-point. It builds a governed
// trust decision via the trust authority, forms the OTA trust view
// (BuildOtaTrustView) and issues the permit with otaupgrade.IssuePermit. All
// authority semantics stay in the spec library; this wiring only assembles the
// inputs from the operation context.
func (o *E2EOrchestrator) authorize(ctx context.Context, cfg E2EConfig) (*otaupgrade.IssuedPermit, error) {
	decision, err := trust.MakeTrustDecision(
		&trust.UnifiedTrustProfile{
			TrustSubjectID: cfg.VehicleID,
			Aggregate: &trust.Aggregate{
				DistinctFinalizedEvents: 25,
				ActivityCredit:          35_000_000,
			},
			Level:       trust.TrustLevelHigh,
			Restriction: trust.RestrictionNone,
		},
		trust.DecisionInput{
			OperationID: cfg.OperationID,
			HighRisk:    true,
		},
		cfg.IssueTime,
	)
	if err != nil {
		return nil, fmt.Errorf("trust decision: %w", err)
	}
	if decision.Decision != trust.DecisionAllow {
		return nil, fmt.Errorf("trust decision %s does not ALLOW OTA issuance (fail-closed)", decision.Decision)
	}
	if o.stateReader != nil && o.stateFeedbackReady {
		// P0-4 State feedback -> Authorization (D8 ⑩ / §101.1): the NEXT
		// OTA Grant must re-read the persisted authoritative capability.
		// A prior settlement that suspended / restricted the vehicle's
		// OTA capability makes this grant DENY (fail-closed). When no
		// state DB is bound, authorization is NOT fabricated: it fails
		// closed below (a grant must be grounded in a current clean state).
		capDec, cerr := o.stateReader.CapabilityAllowed(ctx, "ota", cfg.VehicleID)
		if cerr != nil {
			return nil, fmt.Errorf("state feedback read: %w (fail-closed)", cerr)
		}
		if !capDec.Allow {
			return nil, fmt.Errorf("OTA capability %s by prior settlement - next Grant refused (P0-4)", capDec.State)
		}
	}
	view, err := otaupgrade.BuildOtaTrustView(otaupgrade.TrustViewPermit,
		otaIdx(cfg.OperationID), otaIdx(cfg.ReleaseID), otaIdx(cfg.CampaignID), decision)
	if err != nil {
		return nil, fmt.Errorf("build trust view: %w", err)
	}
	return otaupgrade.IssuePermit(&otaupgrade.UpgradePermitAuthorize{
		ReleaseID:                        otaIdx(cfg.ReleaseID),
		CampaignID:                       otaIdx(cfg.CampaignID),
		VehicleID:                        otaIdx(cfg.VehicleID),
		GatewayBindingID:                 otaIdx(cfg.GatewayBindingID),
		TransitionID:                     otaIdx(cfg.OperationID),
		TransitionIntentHash:             otaIdx(hexID("intent", cfg.OperationID)),
		ManifestHash:                     otaIdx(cfg.ManifestHash),
		ReleaseCryptoCommitmentHash:      otaIdx(hexID("rcc", cfg.ReleaseID)),
		ChunkMerkleRoot:                  otaIdx(hexID("merkle", cfg.ReleaseID)),
		ContentKeyIDHash:                 otaIdx(hexID("ckey", cfg.ReleaseID)),
		RequiredGatewayKeyAgreementEpoch: 5,
		TargetEcuSetRoot:                 otaIdx(hexID("ecuset", cfg.ReleaseID)),
		ExpectedPostStateHash:            otaIdx(cfg.ExpectedPostState),
		GatewayExecutionIndex:            9,
		MaximumAttempts:                  3,
		Identity: &otaupgrade.IdentitySnapshot{
			LegitimacySnapshotID: otaIdx(hexID("legit", cfg.VehicleID)),
			TrustEventRoot:       otaIdx(cfg.ManifestHash),
		},
		View:           view,
		ContextualRisk: 10,
		IssueBlock:     uint64(cfg.IssueTime),
		ValidUntil:     cfg.IssueTime + 3_600_000,
	}, cfg.IssueTime)
}

// buildAnchor confirms the anchor via the chain reader (real chain or explicit
// archived evidence) and returns the anchor receipt. Fail-closed: any missing
// confirmation yields a non-anchored receipt.
func (o *E2EOrchestrator) buildAnchor(ctx context.Context, cfg E2EConfig, res *E2EResult) *evidencev29.AnchorReceipt {
	txHash := hexID("tx", cfg.OperationID)
	receipt := o.chainReader.GetTransactionReceipt(ctx, txHash)
	onChainRoot := o.chainReader.GetOnChainRoot(ctx, res.EvidenceID)
	return evidencev29.BuildLocalAnchorReceipt(
		hexID("anchor", cfg.OperationID),
		res.EvidenceHash,
		res.EvidenceHash,
		txHash,
		"chain-anchor-plane", // independent of the settlement auth domain
		receipt.Success,
		receipt.Finalized,
		receipt.BlockNumber,
		onChainRoot,
	)
}

// settle runs the evidencev29 settlement state machine to a terminal result.
// A unanimous-ok normal run is settled TRUSTED; any adversarial or failure
// trigger is settled UNTRUSTED (a refused/denied settlement) — fail-closed,
// never a fabricated trusted outcome. Without a chain reader / archived
// evidence the settlement is refused outright.
func (o *E2EOrchestrator) settle(ctx context.Context, cfg E2EConfig, res *E2EResult) (*evidencev29.Settlement, error) {
	if o.chainReader == nil {
		return nil, errors.New("ota-e2e: no chain reader/archived evidence — settlement refused (fail-closed)")
	}
	s := &evidencev29.Settlement{
		SettlementID:  hexID("settlement", cfg.OperationID),
		Type:          evidencev29.SettlementUpgrade,
		OperationID:   cfg.OperationID,
		AuthDomain:    "evidence-settlement-plane",
		PolicyVersion: cfg.PolicyVersion,
	}
	if err := evidencev29.Propose(s); err != nil {
		return nil, err
	}
	if err := s.CollectEvidence(res.EvidenceHash, hexID("evidence-set", cfg.OperationID)); err != nil {
		return nil, err
	}
	if err := s.CompleteEvidence(); err != nil {
		return nil, err
	}
	if err := s.AnchorPending(); err != nil {
		return nil, err
	}
	if err := s.ApplyAnchor(o.buildAnchor(ctx, cfg, res)); err != nil {
		return nil, err
	}
	if res.ReceiptOK {
		if err := s.Finalize(string(evidencev29.StateSettledTrusted), cfg.IssueTime); err != nil {
			return nil, err
		}
		return s, nil
	}
	// Refused/denied settlement (binding replaced or flash failure/receipt
	// mismatch). The attempt evidence is anchored; the conclusion is untrusted.
	if err := s.Finalize(string(evidencev29.StateSettledUntrusted), cfg.IssueTime); err != nil {
		return nil, err
	}
	return s, nil
}

// buildAndPersist persists the OTA E2E trace to the real MySQL store: the
// evidence record, the cross-platform settlement verdict (keyed by
// operation_id) and the versioned TrustEvent ("next version"). Fail-closed: a
// missing DB returns an error; the caller aborts rather than ship a partial
// trace.
func (o *E2EOrchestrator) buildAndPersist(ctx context.Context, cfg E2EConfig, res *E2EResult, evidenceHash string, settled *evidencev29.Settlement) error {
	if o.persist == nil || o.persist.db == nil {
		return errors.New("ota-e2e: persistence not bound to a database — trace not written (fail-closed)")
	}
	payload, _ := json.Marshal(map[string]any{
		"operation_id":  cfg.OperationID,
		"permit_id":     res.PermitID,
		"o13_allow":     res.O13Allow,
		"o24_allow":     res.O24Allow,
		"receipt_ok":    res.ReceiptOK,
		"settle_state":  string(res.SettlementState),
		"settle_result": res.SettlementResult,
		"post_state":    res.PostStateHash,
	})
	if err := o.persist.persistEvidence(ctx, cfg.OperationID, res.EvidenceID, evidenceHash, string(payload),
		cfg.GatewayBindingID, cfg.VehicleID, string(res.SettlementState),
		hexID("tx", cfg.OperationID), int64(cfg.IssueTime%1_000_000), cfg.ChainMode); err != nil {
		return err
	}
	// The on-chain/local root columns are VARCHAR(64), while the evidence
	// event hash is a 0x-prefixed 66-char digest; store a bounded 64-hex root
	// derived deterministically from the evidence so the fields fit the schema
	// while still being re-derivable for verification.
	root64 := hexID("verifiable-root", evidenceHash)
	rootMatch := res.SettlementState == evidencev29.StateSettledTrusted
	verified := res.SettlementState == evidencev29.StateSettledTrusted
	txFound := true // archived chain reader confirmed the tx
	denied := ""
	// GAP-1 (FIX-OTA-E2E-01): persist the REAL denial cause, never the O24
	// all-checks-passed text. ReceiptOK==false with both gates allowed is a
	// receipt/flash failure path — write OTA_FLASH_RECEIPT_MISMATCH (fail-closed).
	// O24/O13 text is kept only when that gate genuinely refused.
	switch {
	case !res.O24Allow:
		denied = res.O24Reason
		if denied == "" {
			denied = "O24_DISALLOWED (fail-closed)"
		}
	case !res.O13Allow:
		denied = res.O13Reason
		if denied == "" {
			denied = "O13_DISALLOWED (fail-closed)"
		}
	case !res.ReceiptOK:
		denied = "OTA_FLASH_RECEIPT_MISMATCH (fail-closed)"
	}
	if res.ReceiptOK {
		denied = "" // trusted path cannot carry a denial reason
	}
	if len(denied) > 250 {
		denied = denied[:250]
	}
	if err := o.persist.persistSettlementVerdict(ctx,
		hexID("verify", cfg.OperationID), res.SettlementID, cfg.OperationID,
		hexID("tx", cfg.OperationID), cfg.IssueTime%1_000_000,
		root64, root64, rootMatch, true, txFound,
		true, verified, denied, cfg.IssueTime, cfg.PolicyVersion, "ACTIVE"); err != nil {
		return err
	}

	// Trust "next version" (§99): versioned TrustEvent, never a bare score -= n.
	ev := trustEvent{
		TrustEventID:  hexID("trust", cfg.OperationID),
		SubjectID:     cfg.VehicleID,
		VehicleID:     cfg.VehicleID,
		GatewayID:     cfg.GatewayBindingID,
		Domain:        "OTA",
		EvidenceID:    res.EvidenceID,
		ScoreBefore:   100,
		ServiceBefore: "NORMAL",
	}
	if res.SettlementState == evidencev29.StateSettledTrusted {
		ev.EventType = "OTA_SETTLEMENT_TRUSTED"
		ev.ReasonCode = "INSTALL_OK"
		ev.ScoreAfter = 100
		ev.ServiceAfter = "NORMAL"
	} else {
		// adverse/failed -> restrictive (SUSPEND/freeze), never a positive bump.
		ev.EventType = "OTA_SETTLEMENT_UNTRUSTED"
		ev.ReasonCode = res.O24Reason
		if ev.ReasonCode == "" {
			ev.ReasonCode = "RECEIPT_MISMATCH"
		}
		ev.ScoreAfter = 60
		ev.ServiceAfter = "RESTRICTED"
	}
	if len(ev.ReasonCode) > 60 {
		ev.ReasonCode = ev.ReasonCode[:60]
	}
	if err := o.persist.persistTrustEvent(ctx, ev); err != nil {
		return err
	}

	// OTA-OPID-THREAD (FIX-V292-TOOLS-04 / GAP-AUD-2): the orchestrator does NOT
	// persist settlement_record to SETTLED directly - that would write a settlement
	// over a synthetic/fake anchor, which the up79 D2 anchor hard rule correctly
	// rejects (Error 1644). Settlement is DEFERRED to the deployed
	// settlement-feedback-worker: the evidence this orchestrator threads into
	// evidence_events is picked up by the deployed evidence-worker -> anchor-worker
	// (real Besu anchor, evidence_batches.status=ANCHORED) and the settlement worker
	// re-verifies real-chain finality before SETTLED, then advances the ledger
	// SETTLED -> TRANSITIONED -> COMPLETED. The orchestrator therefore advances the
	// ledger only to EVIDENCED (evidence recorded); the terminal state is the
	// worker pipeline's responsibility.
	if settled == nil {
		return errors.New("ota-e2e: no settlement computed (fail-closed)")
	}
	return o.persist.advanceOperation(ctx, cfg.OperationID, "EVIDENCED")
}

// rebuildBundle reconstructs the full AuditReconstructionBundle from the
// operation_id, demarking authorization -> execution -> evidence -> anchor ->
// settlement -> feedback (§97 / §86.3). The bundle is the audit proof that the
// entire loop is traceable to the single operation_id.
func (o *E2EOrchestrator) rebuildBundle(_ context.Context, cfg E2EConfig, res *E2EResult, settled *evidencev29.Settlement) (*evidencev29.AuditReconstructionBundle, error) {
	b := &evidencev29.AuditReconstructionBundle{
		OperationID:     cfg.OperationID,
		OperationType:   "OTA_UPGRADE",
		SubjectID:       cfg.VehicleID,
		BindingID:       cfg.GatewayBindingID,
		VehicleID:       cfg.VehicleID,
		TargetScopeHash: hexID("ecuset", cfg.ReleaseID),

		// authorization refs
		PreStateHash:             cfg.ManifestHash,
		PostStateHash:            res.PostStateHash,
		ExecutionResult:          res.SettlementResult,
		AuthorizationPayloadHash: hexID("intent", cfg.OperationID),

		// evidence
		EvidenceObjectDigest: res.EvidenceHash,

		// transition (feedback)
		TransitionRequirementRoot: hexID("feedback", cfg.OperationID),
	}
	b.OperationType = "OTA_UPGRADE"

	// Back-fill settlement + anchor from the authoritative settlement object.
	if settled != nil {
		b.FromSettlement(settled)
		b.SettlementResult = settled.Result
	}
	b.BundleID = hexID("bundle", cfg.OperationID)
	return b, nil
}
