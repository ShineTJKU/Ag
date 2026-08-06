package taplus

import (
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// TARA / SecurityGoal (preview.md §81)
// ---------------------------------------------------------------------------

func TestThreatCatalogFrozenT01ToT16(t *testing.T) {
	th := Threats()
	if len(th) != 16 {
		t.Fatalf("threat catalog length = %d, want 16", len(th))
	}
	for _, x := range th {
		if !strings.HasPrefix(x.ThreatID, "T-") {
			t.Errorf("threat id %q missing T- prefix", x.ThreatID)
		}
	}
	// T-16 must exist (chain quorum loss is a WP10 acceptance target).
	if _, ok := ThreatByID("T-16"); !ok {
		t.Fatal("T-16 (chain quorum loss / recovery fork) must exist in the catalog")
	}
}

func TestSecurityGoalDeterministicIDAndValidation(t *testing.T) {
	g1, err := NewSecurityGoal("T-01", "asset-root", "AUTHENTICITY", "mit-root", "tc-root", 2, GoalProposed)
	if err != nil {
		t.Fatalf("NewSecurityGoal: %v", err)
	}
	g2, err := NewSecurityGoal("T-01", "asset-root", "AUTHENTICITY", "mit-root", "tc-root", 2, GoalProposed)
	if err != nil {
		t.Fatalf("NewSecurityGoal again: %v", err)
	}
	if g1.GoalID == "" {
		t.Fatal("GoalID must be a non-empty deterministic hash")
	}
	if g1.GoalID != g2.GoalID {
		t.Errorf("deterministic GoalID mismatch: %s vs %s", g1.GoalID, g2.GoalID)
	}
	// invalid property
	if _, err := NewSecurityGoal("T-01", "a", "NOT_A_PROP", "m", "t", 0, GoalProposed); err == nil {
		t.Fatal("invalid security_property must be rejected")
	}
	// unknown threat
	if _, err := NewSecurityGoal("T-99", "a", "INTEGRITY", "m", "t", 0, GoalProposed); err == nil {
		t.Fatal("unknown threat_id must be rejected")
	}
}

func TestTARARegistryOneGoalPerThreatAndCoverage(t *testing.T) {
	r := NewTARARegistry()
	g1, _ := NewSecurityGoal("T-01", "assetA", "AUTHENTICITY", "m", "t", 1, GoalApproved)
	g2, _ := NewSecurityGoal("T-16", "assetQ", "AVAILABILITY", "m", "t", 3, GoalVerified)
	if err := r.Register(g1); err != nil {
		t.Fatalf("register g1: %v", err)
	}
	if err := r.Register(g2); err != nil {
		t.Fatalf("register g2: %v", err)
	}
	dup, _ := NewSecurityGoal("T-01", "assetB", "INTEGRITY", "m2", "t2", 1, GoalProposed)
	if err := r.Register(dup); err == nil {
		t.Fatal("must reject a second goal for the same threat (T-01)")
	}
	covered, total := r.CoverageSummary()
	if total != 16 {
		t.Fatalf("total threats = %d, want 16", total)
	}
	if covered != 2 {
		t.Fatalf("covered = %d, want 2 (only T-01, T-16 registered)", covered)
	}
}

// ---------------------------------------------------------------------------
// ComplianceTrace (preview.md §81.5) — V-PRIVACY-COMPLIANCE ComplianceTrace
// 状态不得虚报
// ---------------------------------------------------------------------------

func TestComplianceAlwaysStartsUnassessed(t *testing.T) {
	rec, err := NewComplianceTraceRecord("UN R155", "2023/01", "5.2.1.1", ApplicabilityPartial)
	if err != nil {
		t.Fatalf("NewComplianceTraceRecord: %v", err)
	}
	if rec.AssessmentStatus != StatusUnassessed {
		t.Fatalf("new trace record must be UNASSESSED, got %s", rec.AssessmentStatus)
	}
	if err := rec.AdvanceAssessment(StatusVerified); err == nil {
		t.Fatal("cannot advance to VERIFIED without design/test/evidence roots")
	}
	na, _ := NewComplianceTraceRecord("ISO/SAE 21434", "2021", "clause-x", ApplicabilityNotApplicable)
	if err := na.AdvanceAssessment(StatusDesigned); err == nil {
		t.Fatal("NOT_APPLICABLE clause must remain UNASSESSED")
	}
}

func TestComplianceCannotFabricateHigherStatus(t *testing.T) {
	rec, _ := NewComplianceTraceRecord("GB 44495", "2025", "5.3", ApplicabilityApplicable)
	if err := rec.SetDesignRoot("design-root-1"); err != nil {
		t.Fatalf("SetDesignRoot: %v", err)
	}
	if err := rec.AdvanceAssessment(StatusDesigned); err != nil {
		t.Fatalf("advance to DESIGNED: %v", err)
	}
	if err := rec.AdvanceAssessment(StatusVerified); err == nil {
		t.Fatal("cannot jump to VERIFIED without test+evidence roots")
	}
	if err := rec.SetTestCaseRoot("tc-root"); err != nil {
		t.Fatalf("SetTestCaseRoot: %v", err)
	}
	if err := rec.SetEvidenceRoot("ev-root"); err != nil {
		t.Fatalf("SetEvidenceRoot: %v", err)
	}
	if err := rec.AdvanceAssessment(StatusImplemented); err != nil {
		t.Fatalf("advance to IMPLEMENTED: %v", err)
	}
	if err := rec.AdvanceAssessment(StatusVerified); err != nil {
		t.Fatalf("advance to VERIFIED: %v", err)
	}
	if err := rec.AdvanceAssessment(StatusDesigned); err == nil {
		t.Fatal("downgrade must be rejected")
	}
}

func TestComplianceRepositoryHonestUnassessedView(t *testing.T) {
	repo := NewComplianceRepository()
	unassessed, _ := NewComplianceTraceRecord("UN R155", "2024", "clause-a", ApplicabilityApplicable)
	assessed, _ := NewComplianceTraceRecord("ISO/SAE 21434", "2021", "clause-b", ApplicabilityApplicable)
	assessed.SetDesignRoot("d")
	assessed.SetTestCaseRoot("t")
	assessed.SetEvidenceRoot("e")
	assessed.AdvanceAssessment(StatusImplemented)
	repo.Put(unassessed)
	repo.Put(assessed)
	un := repo.ListUnassessed()
	if len(un) != 1 || un[0].ClauseID != "clause-a" {
		t.Fatalf("ListUnassessed = %d records, want exactly the honest unassessed view (1)", len(un))
	}
	ext, _ := NewComplianceTraceRecord("UN R156", "2024", "clause-c", ApplicabilityApplicable)
	if err := ext.AdvanceAssessment(StatusExternalAssessed); err == nil {
		t.Fatal("EXTERNALLY_ASSESSED without roots must be rejected")
	}
}

// ---------------------------------------------------------------------------
// Retention / DataClassification (preview.md §82.1/.3) — V-PRIVACY-COMPLIANCE
// 数据分类 + Retention
// ---------------------------------------------------------------------------

func TestDefaultRetentionPoliciesCoverAllCategoriesAndValidate(t *testing.T) {
	pols := DefaultRetentionPolicies()
	if err := ValidatePolicySet(pols); err != nil {
		t.Fatalf("ValidatePolicySet(defaults): %v", err)
	}
	catalog := NewRetentionCatalog()
	for _, cat := range allCategories {
		if _, ok := catalog.PolicyFor(cat); !ok {
			t.Fatalf("no retention policy for category %s", cat)
		}
	}
	secPol, _ := catalog.PolicyFor(CategoryCryptoSecret)
	if secPol.RetentionDays != 0 {
		t.Fatalf("crypto secret retention = %d days, want 0 (shortest lifecycle)", secPol.RetentionDays)
	}
	// PUBLIC category must be NeverRetained.
	pubPol, _ := catalog.PolicyFor(CategoryPublic)
	if pubPol.Disposal != DisposalNeverRetained {
		t.Fatalf("PUBLIC disposal = %q, want NEVER_RETAINED", pubPol.Disposal)
	}
}

func TestSecretPolicyPurgesImmediatelyButNotInUseKey(t *testing.T) {
	catalog := NewRetentionCatalog()
	now := time.Now().UTC()
	// An IN-USE key: its disposable-instant is still in the future (not yet
	// retired), so it is NOT due for disposal.
	future := now.Add(1 * time.Hour)
	due, _, err := catalog.IsRetentionDue(CategoryCryptoSecret, future, now)
	if err != nil {
		t.Fatalf("IsRetentionDue: %v", err)
	}
	if due {
		t.Fatal("an in-use (not-yet-retired) key must not be due for disposal")
	}
	// A RETIRED key (disposable-instant in the past) IS due for shortest-lifecycle
	// disposal.
	old := now.Add(-48 * time.Hour)
	due, p, _ := catalog.IsRetentionDue(CategoryCryptoSecret, old, now)
	if !due {
		t.Fatal("a retired secret must be due for shortest-lifecycle disposal")
	}
	if p.Disposal != DisposalPurge {
		t.Fatalf("crypto secret disposal = %q, want PURGE", p.Disposal)
	}
}

func TestPolicySetRejectsInvalidConfig(t *testing.T) {
	bad := []RetentionPolicy{
		{PolicyID: "x", DataCategory: CategoryConfidential, RetentionDays: 0, Disposal: DisposalPurge, ImmutableChain: true},
	}
	if err := ValidatePolicySet(bad); err == nil {
		t.Fatal("non-secret 0-day policy must be rejected")
	}
	// PUBLIC data must be NeverRetained.
	badPub := []RetentionPolicy{
		{PolicyID: "y", DataCategory: CategoryPublic, RetentionDays: 30, Disposal: DisposalPurge, ImmutableChain: false},
	}
	if err := ValidatePolicySet(badPub); err == nil {
		t.Fatal("PUBLIC category that is retained must be rejected")
	}
}

func TestDataProcessingRecordValidation(t *testing.T) {
	if _, err := NewDataProcessingRecord(CategoryCryptoSecret, 0, "basis", "org", "proc", "mini", "rp1", "geo", "ac", "del"); err == nil {
		t.Fatal("crypto secret processing without purpose must be rejected")
	}
	rec, err := NewDataProcessingRecord(CategoryPersonal, 1, "basis-root", "org-1", "proc-root", "mini-hash", "rp-personal", "CN", "ac-policy", "del-policy")
	if err != nil {
		t.Fatalf("NewDataProcessingRecord: %v", err)
	}
	if rec.ProcessingID == "" {
		t.Fatal("processing id must be a deterministic hash")
	}
}

// ---------------------------------------------------------------------------
// PseudonymResolverGovernance (preview.md §82.5) — V-PRIVACY-COMPLIANCE
// 伪名解析门限 + Audit Export + 删除链下映射(policy)
// ---------------------------------------------------------------------------

func TestPseudonymResolutionRequiresMultiDomainApproval(t *testing.T) {
	gov, err := NewPseudonymResolverGovernance(2, 90)
	if err != nil {
		t.Fatalf("NewPseudonymResolverGovernance: %v", err)
	}
	req := ResolutionRequest{PseudonymID: "pseudo-1", PurposeCode: "LEGAL_INVESTIGATION", CaseID: "case-a", RequestorID: "auditor-1"}
	now := time.Now().UTC()
	if _, err := gov.Resolve(req, now, "subject real name"); err == nil {
		t.Fatal("resolution must fail before the multi-domain threshold is met")
	}
	if err := gov.AddApproval("pseudo-1", "domain-a", "approver-1", now); err != nil {
		t.Fatalf("AddApproval a: %v", err)
	}
	if _, err := gov.Resolve(req, now, "subject real name"); err == nil {
		t.Fatal("still below threshold (1<2): must fail")
	}
	if err := gov.AddApproval("pseudo-1", "domain-b", "approver-2", now); err != nil {
		t.Fatalf("AddApproval b: %v", err)
	}
	audit, err := gov.Resolve(req, now, "subject real name")
	if err != nil {
		t.Fatalf("resolve after threshold: %v", err)
	}
	if audit.AuditID == "" {
		t.Fatal("resolution must produce a non-empty audit id (per-resolution AuditEvent)")
	}
	if len(gov.ResolutionsFor("pseudo-1")) != 1 {
		t.Fatal("must have exactly 1 resolution audit for pseudo-1")
	}
	if err := gov.AddApproval("pseudo-1", "domain-b", "approver-2b", now); err == nil {
		t.Fatal("domain b double-approval must be rejected")
	}
}

func TestPseudonymPurposeAndCaseScopeRequired(t *testing.T) {
	gov, _ := NewPseudonymResolverGovernance(1, 90)
	now := time.Now().UTC()
	gov.AddApproval("p", "domain-a", "a1", now)
	if _, err := gov.Resolve(ResolutionRequest{PseudonymID: "p", PurposeCode: "X", CaseID: "", RequestorID: "r"}, now, "n"); err == nil {
		t.Fatal("resolution without a case scope must fail")
	}
}

func TestPseudonymMaterialExpiry(t *testing.T) {
	gov, _ := NewPseudonymResolverGovernance(1, 30)
	now := time.Now().UTC()
	gov.AddApproval("pseudo-x", "domain-a", "a1", now)
	audit, err := gov.Resolve(ResolutionRequest{PseudonymID: "pseudo-x", PurposeCode: "LAW_ENFORCEMENT", CaseID: "case-z", RequestorID: "r"}, now, "subject")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if gov.MaterialExpired(audit, now.Add(10*24*time.Hour)) {
		t.Fatal("10-day-old material must not be expired (30-day policy)")
	}
	if !gov.MaterialExpired(audit, now.Add(31*24*time.Hour)) {
		t.Fatal("31-day-old material must be expired (30-day policy) -> delete/seal off-chain mapping")
	}
}

// ---------------------------------------------------------------------------
// Dispute / Correction / Appeal (preview.md §82.4) — 纠错和Reversal + 申诉
// ---------------------------------------------------------------------------

func TestCorrectionReversalPreservesHistoryAndUpdatesCurrentView(t *testing.T) {
	j := NewCorrectionJournal()
	now := time.Now().UTC()
	c, err := j.Submit("vehicle-1", KindCorrection, "telemetry-record-9", "incorrect odometer value", now)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if err := j.Review(c.CaseID); err != nil {
		t.Fatalf("Review: %v", err)
	}
	orig := HashOfCanonical("tee", "old-odo:12345")
	corr := HashOfCanonical("tee", "new-odo:12111")
	if _, err := j.ApplyCorrection(c.CaseID, "reviewer-1", orig, corr, now.Add(time.Minute)); err != nil {
		t.Fatalf("ApplyCorrection: %v", err)
	}
	eff, corrected := j.CurrentEffectiveValue("telemetry-record-9")
	if !corrected || eff != corr {
		t.Fatalf("current effective value must be the corrected hash, got effective=%t", corrected)
	}
	if len(j.History()) != 1 {
		t.Fatalf("history length = %d, want 1 correction event", len(j.History()))
	}
	ev := j.History()[0]
	if ev.OriginalValueHash != orig {
		t.Fatalf("original hash must be retained in the journal, got %q", ev.OriginalValueHash)
	}
	if !ev.OnChainHistoryPreserved {
		t.Fatal("correction must preserve on-chain history (original + reversal)")
	}
}

func TestAppealOfAutomatedDecision(t *testing.T) {
	j := NewCorrectionJournal()
	now := time.Now().UTC()
	c, err := j.Submit("subject-2", KindAppeal, "trust-decision-snap-45", "decision was based on stale data", now)
	if err != nil {
		t.Fatalf("Submit appeal: %v", err)
	}
	if err := j.Review(c.CaseID); err != nil {
		t.Fatalf("Review: %v", err)
	}
	if err := j.Reject(c.CaseID, "evidence re-checked: decision stands"); err != nil {
		t.Fatalf("Reject: %v", err)
	}
	if err := j.EscalateAppeal(c.CaseID); err != nil {
		t.Fatalf("EscalateAppeal: %v", err)
	}
	if got := j.Case(c.CaseID); got == nil || got.Status != DisputeStatusAppealed {
		t.Fatalf("case status = %v, want APPEALED", got)
	}
}
