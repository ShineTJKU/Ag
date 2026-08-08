// Package audstatussvc provides the authoritative AUD acceptance status and
// release-gate summary for the operations console.
//
// This service backs GET /api/v1/audit/aud-status. The first phase uses a
// code-embedded authoritative table (Source=STATIC_SNAPSHOT) so the frontend
// no longer hardcodes AUD status. Future phases may swap the in-memory table
// for a DB- or report-derived source without changing the response contract.
//
// Honesty rules (must NOT be reported as PASS/CLOSED):
//   - AUD-09/10/11 (Command worker create/poll/ack full chain) -> PLANNED
//   - Capacity test (100/500/1000 gateway load) -> READY_FOR_LOADTEST
//   - Contracts test (Hardhat) -> SKIPPED when node_modules missing
//   - Gateway CTest ("No tests were found") -> NOT_EXECUTED
//   - Git metadata BROKEN -> release tag BLOCKED
package audstatussvc

import "time"

// Service is the AUD status aggregator. It is stateless; the authoritative
// table is built once at construction time.
type Service struct {
	items []AudStatusItem
}

// NewService constructs the Service with the current authoritative AUD table.
func NewService() *Service {
	return &Service{items: authoritativeAudTable()}
}

// AudStatusResponse is the top-level response of GET /api/v1/audit/aud-status.
type AudStatusResponse struct {
	Overall     string              `json:"overall"` // FULL_PASS | PARTIAL_PASS | FAIL
	GeneratedAt string              `json:"generated_at"`
	Source      string              `json:"source"` // STATIC_SNAPSHOT | DB | REPORT_DERIVED
	Summary     AudSummary          `json:"summary"`
	Items       []AudStatusItem     `json:"items"`
	ReleaseGate ReleaseGateSummary  `json:"release_gate"`
}

// AudSummary is the count breakdown of AUD items.
type AudSummary struct {
	Closed  int `json:"closed"`
	Planned int `json:"planned"`
	Partial int `json:"partial"`
	Failed  int `json:"failed"`
	Total   int `json:"total"`
}

// AudStatusItem is a single AUD acceptance item.
type AudStatusItem struct {
	AudID         string     `json:"aud_id"`
	Title         string     `json:"title"`
	Status        string     `json:"status"` // CLOSED | PLANNED | PARTIAL | FAILED | SKIPPED | NOT_EXECUTED
	Severity      string     `json:"severity"` // success | warning | danger | neutral
	Description   string     `json:"description"`
	EvidenceRefs  []string   `json:"evidence_refs"`
	LastVerifiedAt *time.Time `json:"last_verified_at,omitempty"`
	Notes         string     `json:"notes,omitempty"`
}

// ReleaseGateSummary is the release-gate block of the response.
type ReleaseGateSummary struct {
	GitMetadata  string `json:"git_metadata"`   // OK | BROKEN
	ReleaseTag   string `json:"release_tag"`    // AVAILABLE | BLOCKED
	CleanSnapshot string `json:"clean_snapshot"` // AVAILABLE | PARTIAL_VALID | NOT_AVAILABLE
	CapacityTest string `json:"capacity_test"`  // PASS | READY_FOR_LOADTEST | NOT_EXECUTED
	ContractsTest string `json:"contracts_test"` // PASS | SKIPPED | NOT_EXECUTED
	GatewayCTest string `json:"gateway_ctest"`  // PASS | NOT_EXECUTED
	Overall      string `json:"overall"`        // FULL_PASS | PARTIAL_PASS | FAIL
}

// GetAudStatus returns the full AUD status response.
//
// Current authoritative state (per release_gate_final_fix_report.md):
//   - AUD-01..AUD-08: CLOSED
//   - AUD-09..AUD-11: PLANNED (Command worker full chain not implemented)
//   - AUD-12..AUD-16: CLOSED
//   - total=16, closed=13, planned=3, overall=PARTIAL_PASS
//
// Release gate:
//   - Git metadata BROKEN -> release tag BLOCKED
//   - Clean snapshot AVAILABLE (clean source archive, no git tag)
//   - CapacityTest READY_FOR_LOADTEST (no real 100/500/1000 gateway run)
//   - ContractsTest SKIPPED (Hardhat node_modules missing / tests not run)
//   - GatewayCTest NOT_EXECUTED (CTest "No tests were found")
func (s *Service) GetAudStatus() AudStatusResponse {
	summary := AudSummary{Total: len(s.items)}
	for _, it := range s.items {
		switch it.Status {
		case "CLOSED":
			summary.Closed++
		case "PLANNED":
			summary.Planned++
		case "PARTIAL":
			summary.Partial++
		case "FAILED":
			summary.Failed++
		}
	}

	overall := "FAIL"
	switch {
	case summary.Closed == summary.Total && summary.Failed == 0:
		overall = "FULL_PASS"
	case summary.Failed > 0:
		overall = "FAIL"
	default:
		overall = "PARTIAL_PASS"
	}

	gate := ReleaseGateSummary{
		GitMetadata:   "BROKEN",
		ReleaseTag:    "BLOCKED",
		CleanSnapshot: "AVAILABLE",
		CapacityTest:  "READY_FOR_LOADTEST",
		ContractsTest: "SKIPPED",
		GatewayCTest:  "NOT_EXECUTED",
	}
	// Release gate overall mirrors the AUD overall: PARTIAL_PASS because
	// planned items + broken git metadata block a FULL_PASS.
	gate.Overall = "PARTIAL_PASS"

	return AudStatusResponse{
		Overall:     overall,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Source:      "STATIC_SNAPSHOT",
		Summary:     summary,
		Items:       s.items,
		ReleaseGate: gate,
	}
}

// authoritativeAudTable returns the current authoritative AUD-01..AUD-16 list.
//
// This is the single source of truth for the operations console. It MUST NOT
// report PLANNED / NOT_EXECUTED / SKIPPED items as CLOSED/PASS.
func authoritativeAudTable() []AudStatusItem {
	return []AudStatusItem{
		{
			AudID:       "AUD-01",
			Title:       "Cloud API health & JWT auth",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Cloud API /health and JWT-protected routes verified via verify_full.ps1 login step.",
			EvidenceRefs: []string{"verify_full.ps1:login", "go test ./..."},
		},
		{
			AudID:       "AUD-02",
			Title:       "Gateway enrollment & identity binding",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Proof-of-possession enrollment, fingerprint uniqueness, and ACTIVE status gating enforced.",
			EvidenceRefs: []string{"gateway identity tests", "enrollment handler"},
		},
		{
			AudID:       "AUD-03",
			Title:       "Evidence event ingress & hash chain",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Gateway-signed evidence events written to evidence_events with continuous hash chain.",
			EvidenceRefs: []string{"evidencesvc.PostEvent", "protocol.EventHash 7-field"},
		},
		{
			AudID:       "AUD-04",
			Title:       "Merkle Tree batch integrity (off-chain)",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "merkle_root is the only integrity root; verify-integrity / merkle-proof / verify-proof closed loop.",
			EvidenceRefs: []string{"evidence_merkle.go", "merkle_golden_test.go"},
		},
		{
			AudID:       "AUD-05",
			Title:       "Evidence on-chain anchor (Besu)",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Anchor worker writes merkle_root on-chain; receipt write-back with block_number > 0.",
			EvidenceRefs: []string{"anchor-worker", "verify_ota_e2e.py"},
		},
		{
			AudID:       "AUD-06",
			Title:       "OTA E2E (campaign -> install -> evidence -> anchor)",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Full OTA flow verified: gateway install success, runtime files, evidence_events, anchored batches.",
			EvidenceRefs: []string{"verify_ota_e2e.py"},
		},
		{
			AudID:       "AUD-07",
			Title:       "Digital Key server-authoritative authorization",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Gateway must not trust client-reported auth status; server-side DB is authority.",
			EvidenceRefs: []string{"digital_key_authorizations handler"},
		},
		{
			AudID:       "AUD-08",
			Title:       "V2X trust policy & candidate pool",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "TrustPolicy.Evaluate + CandidatePool.Vote; LOW/LIMITED excluded, ISOLATED/BANNED denied.",
			EvidenceRefs: []string{"v2x worker"},
		},
		{
			AudID:       "AUD-09",
			Title:       "Command worker create/poll/ack full chain",
			Status:      "PLANNED",
			Severity:    "warning",
			Description: "Command module create -> poll -> ack full link not implemented; worker in PLANNED state.",
			EvidenceRefs: []string{},
			Notes:        "Command worker moved to Docker compose profile; not started by default. Full chain BACKEND_REQUIRED.",
		},
		{
			AudID:       "AUD-10",
			Title:       "Command delivery & timeout lifecycle",
			Status:      "PLANNED",
			Severity:    "warning",
			Description: "Cloud -> vehicle command delivery/ack/timeout state machine not implemented.",
			EvidenceRefs: []string{},
			Notes:        "Depends on AUD-09. BACKEND_REQUIRED.",
		},
		{
			AudID:       "AUD-11",
			Title:       "Command audit & evidence correlation",
			Status:      "PLANNED",
			Severity:    "warning",
			Description: "Command lifecycle audit events and evidence correlation not implemented.",
			EvidenceRefs: []string{},
			Notes:        "Depends on AUD-09/10. BACKEND_REQUIRED.",
		},
		{
			AudID:       "AUD-12",
			Title:       "Gateway governance audit",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Governance audit requests use correct method/path + GatewaySignature.",
			EvidenceRefs: []string{"governance audit handler"},
		},
		{
			AudID:       "AUD-13",
			Title:       "Live ingress security boundary (ACTIVE only)",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Live ingress accepts only gateways with status=ACTIVE; VERIFIED is identity proof only.",
			EvidenceRefs: []string{"test_high_concurrency_ingress.ps1 -AutoEnrollFixture"},
		},
		{
			AudID:       "AUD-14",
			Title:       "RevokeAuthorization soft delete",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Revoke uses UPDATE (status=REVOKED, revoked_at, revoked_reason, audit_event_id), not DELETE.",
			EvidenceRefs: []string{"RevokeAuthorization handler", "up40"},
		},
		{
			AudID:       "AUD-15",
			Title:       "Console Web Docker service-name networking",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Console Web Docker containers use Docker service names, not 127.0.0.1, for inter-service calls.",
			EvidenceRefs: []string{"vite.config.ts", "docker-compose"},
		},
		{
			AudID:       "AUD-16",
			Title:       "Merkle full migration (legacy batch_root removed)",
			Status:      "CLOSED",
			Severity:    "success",
			Description: "Legacy concat-hash batch_root removed from main flow; merkle_root is the only integrity root.",
			EvidenceRefs: []string{"evidence_merkle_full_migration_report.md"},
		},
	}
}
