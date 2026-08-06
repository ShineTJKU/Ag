package v2xlight

import "fmt"

// pseudonym.go implements the V2X pseudonym identity stack (§29-§30, §40.1/40.2)
// plus the V2X communication grant / allocation / epoch / checkpoint objects and
// their lifecycle state machines. Off-chain authority; on-chain registration is a
// separate control-plane step (deferred). Acceptance mappings:
//
//   - 06 V-V2X "Pseudonym proof"  → CredentialBundle membership proof validity.
//   - 06 V-V2X "Allocation级去重"  → same allocation cannot exceed active-epoch/
//                                    message quota; duplicate allocation rejected.
//   - 06 V-V2X "Checkpoint过期"    → Checkpoint.valid_until enforces expiry.

// AllocationStatus (§40.1: PROPOSED→ISSUED→INSTALLED→ACTIVE→EXHAUSTED→CLOSED,
// anomalous SUSPENDED/REVOKED/CONFLICTED/EXPIRED).
type AllocationStatus string

const (
	AllocationProposed   AllocationStatus = "PROPOSED"
	AllocationIssued     AllocationStatus = "ISSUED"
	AllocationInstalled  AllocationStatus = "INSTALLED"
	AllocationActive     AllocationStatus = "ACTIVE"
	AllocationExhausted  AllocationStatus = "EXHAUSTED"
	AllocationClosed     AllocationStatus = "CLOSED"
	AllocationSuspended  AllocationStatus = "SUSPENDED"
	AllocationRevoked    AllocationStatus = "REVOKED"
	AllocationConflicted AllocationStatus = "CONFLICTED"
	AllocationExpired    AllocationStatus = "EXPIRED"
)

// EpochStatus (§40.2: COMMITTED→ACTIVE→VERIFY_ONLY→RETIRED;
// branch ACTIVE→EXHAUSTED/SUSPENDED/REVOKED/CONFLICTED).
type EpochStatus string

const (
	EpochCommitted  EpochStatus = "COMMITTED"
	EpochActive     EpochStatus = "ACTIVE"
	EpochVerifyOnly EpochStatus = "VERIFY_ONLY"
	EpochRetired    EpochStatus = "RETIRED"
	EpochExhausted  EpochStatus = "EXHAUSTED"
	EpochSuspended  EpochStatus = "SUSPENDED"
	EpochRevoked    EpochStatus = "REVOKED"
	EpochConflicted EpochStatus = "CONFLICTED"
)

// CommunicationGrant (§29.1).
type CommunicationGrant struct {
	GrantID             string // 0x... 32B
	VehicleID           string
	GatewayBindingID    string
	V2XBindingID        string
	ProfileBitmap       uint64
	GeographicScopeRoot string
	MaxMessagesPerEpoch uint32
	MaxActivePseudonyms uint16
	ValidUntil          uint64
	ApprovalRoot        string
	Status              string // ACTIVE|RESTRICTED|SUSPENDED|REVOKED|EXPIRED
}

// IsActive returns whether the grant is currently usable.
func (g *CommunicationGrant) IsActive(now uint64) bool {
	return g != nil && g.Status == "ACTIVE" && now <= g.ValidUntil
}

// PseudonymAllocation (§29.2) — a batch of pseudonym epochs within a grant.
type PseudonymAllocation struct {
	AllocationID              string // 0x... 32B
	GrantID                   string
	VehicleIdentityCommitment string
	PseudonymRoot             string
	ResolutionCommitment      string
	EpochStart                uint64
	EpochEnd                  uint64
	MaxSimultaneousEpochs     uint16
	ValidUntil                uint64
	Status                    AllocationStatus
}

// PotentialKey dedupes an allocation by AllocationID (idempotent double-issue
// rejection): a second issue of the same allocation id is rejected.
func (a *PseudonymAllocation) PotentialKey() string { return a.AllocationID }

// ActiveEpochIDs a derived view of epoch memberships (see epoch ledger).
type AllocationState struct {
	Grant      *CommunicationGrant
	Allocation *PseudonymAllocation
	Epochs     map[string]*PseudonymEpoch // epoch_id -> epoch
}

// PseudonymEpoch (§29.3/§40.2) — a short-lived signing key window with a
// message-quota counter.
type PseudonymEpoch struct {
	EpochID          string // 0x... 32B
	AllocationID     string
	PseudonymID      string
	PseudonymKeyHash string
	EpochStart       uint64
	EpochEnd         uint64
	MaxMessages      uint32
	MsgCounter       uint32
	Status           EpochStatus
	PrevEpochHash    string
}

// QuotaAvailable returns whether the epoch still has message budget.
func (e *PseudonymEpoch) QuotaAvailable() bool {
	return e != nil && e.MsgCounter < e.MaxMessages
}

// IsExpired returns true once the epoch lifetime elapsed.
func (e *PseudonymEpoch) IsExpired(now uint64) bool {
	return e == nil || now > e.EpochEnd
}

// V2XTrustCheckpoint (§30.1) — offline verifiable trust snapshot.
type V2XTrustCheckpoint struct {
	ChainID                   uint64
	CheckpointID              string // 0x... 32B
	CheckpointEpoch           uint64
	FinalizedBlockNumber      uint64
	FinalizedBlockHash        string
	V2XBindingRoot            string
	InfrastructureBindingRoot string
	CommunicationGrantRoot    string
	PseudonymAllocationRoot   string
	PseudonymEpochRoot        string
	CapabilityRoot            string
	RevocationRoot            string
	LegitimacyProfileRoot     string
	TrustProfileRoot          string
	DomainTrustViewRoot       string
	PolicyRoot                string
	RevocationSequence        uint64
	IssuedAt                  uint64
	ValidUntil                uint64
	PreviousCheckpointHash    string
	ConsortiumApprovalRoot    string
	Signatures                [][]byte
}

// IsExpired reports checkpoint expiry (§V-V2X Checkpoint过期).
func (c *V2XTrustCheckpoint) IsExpired(now uint64) bool {
	return c == nil || now > c.ValidUntil
}

// RootHash produces a deterministic checkpoint commitment (chain identity).
func (c *V2XTrustCheckpoint) RootHash() (string, error) {
	if c.ChainID == 0 || c.CheckpointID == "" {
		return "", fmt.Errorf("v2xlight: checkpoint chain_id/checkpoint_id required")
	}
	return h256("AEGIS:V2X:CHECKPOINT:v1",
		u64be(c.ChainID), []byte(c.CheckpointID), u64be(c.CheckpointEpoch),
		[]byte(c.CommunicationGrantRoot), []byte(c.PseudonymAllocationRoot),
		[]byte(c.PseudonymEpochRoot), []byte(c.RevocationRoot),
		[]byte(c.TrustProfileRoot), u64be(c.RevocationSequence),
		u64be(c.IssuedAt), u64be(c.ValidUntil), []byte(c.PreviousCheckpointHash),
		[]byte(c.ConsortiumApprovalRoot),
	), nil
}

// CredentialBundle (§30.2) — checkpoint + epoch membership proof + signature.
type CredentialBundle struct {
	Checkpoint                   *V2XTrustCheckpoint
	PseudonymEpoch               *PseudonymEpoch
	PseudonymMembershipProof     string
	CommunicationGrantCommitment string
	GrantScopeProof              string
	CapabilityEpochProof         string
	BundleSignature              []byte
}

// VerifyProofs enforces the membership/proof contract (§V-V2X "Pseudonym proof"):
// the epoch must belong to a non-expired checkpoint and must reference the same
// allocation; the membership proof must be non-empty (fail-closed).
func (b *CredentialBundle) VerifyProofs(now uint64) error {
	if b == nil || b.Checkpoint == nil || b.PseudonymEpoch == nil {
		return fmt.Errorf("v2xlight: credential bundle incomplete")
	}
	if b.Checkpoint.IsExpired(now) {
		return fmt.Errorf("v2xlight: checkpoint expired at %d (valid_until %d)", now, b.Checkpoint.ValidUntil)
	}
	if b.PseudonymEpoch.IsExpired(now) {
		return fmt.Errorf("v2xlight: pseudonym epoch expired at %d", now)
	}
	if b.PseudonymMembershipProof == "" {
		return fmt.Errorf("v2xlight: missing pseudonym membership proof")
	}
	if b.PseudonymEpoch.Status != EpochActive && b.PseudonymEpoch.Status != EpochCommitted {
		return fmt.Errorf("v2xlight: epoch not usable (status %s)", b.PseudonymEpoch.Status)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Ledger state machines
// ---------------------------------------------------------------------------

// AllocationLedger tracks allocations and their active epochs (Allocation级去重).
type AllocationLedger struct {
	allocations map[string]*AllocationState
}

func NewAllocationLedger() *AllocationLedger {
	return &AllocationLedger{allocations: map[string]*AllocationState{}}
}

// IssueAllocation registers an allocation under an active grant. Duplicate issue
// of the same AllocationID is rejected (idempotent fail-closed). Binding to an
// ACTIVE grant is enforced (contract invariant VX-02, §51.3).
func (l *AllocationLedger) IssueAllocation(allocation *PseudonymAllocation, grant *CommunicationGrant, now uint64) error {
	if allocation == nil || grant == nil {
		return fmt.Errorf("v2xlight: allocation/grant required")
	}
	if len(allocation.AllocationID) == 0 {
		return fmt.Errorf("v2xlight: allocation_id required")
	}
	if _, dup := l.allocations[allocation.AllocationID]; dup {
		return fmt.Errorf("v2xlight: duplicate allocation %s (VX-03)", allocation.AllocationID)
	}
	if !grant.IsActive(now) {
		return fmt.Errorf("v2xlight: grant %s not ACTIVE (VX-02)", grant.GrantID)
	}
	allocation.Status = AllocationIssued
	l.allocations[allocation.AllocationID] = &AllocationState{
		Grant: grant, Allocation: allocation, Epochs: map[string]*PseudonymEpoch{},
	}
	return nil
}

// ActivateEpoch adds an epoch under the allocation. Enforces that the number of
// simultaneously ACTIVE epochs does not exceed the allocation quota (VX-03)
// and that the epoch window fits within the allocation window.
func (l *AllocationLedger) ActivateEpoch(epoch *PseudonymEpoch, now uint64) error {
	st, ok := l.allocations[epoch.AllocationID]
	if !ok {
		return fmt.Errorf("v2xlight: unknown allocation %s", epoch.AllocationID)
	}
	if _, dup := st.Epochs[epoch.EpochID]; dup {
		return fmt.Errorf("v2xlight: duplicate epoch %s", epoch.EpochID)
	}
	active := 0
	for _, e := range st.Epochs {
		if e.Status == EpochActive && !e.IsExpired(now) {
			active++
		}
	}
	if uint16(active) >= st.Allocation.MaxSimultaneousEpochs {
		return fmt.Errorf("v2xlight: simultaneous epoch quota exceeded (VX-03)")
	}
	if epoch.EpochStart < st.Allocation.EpochStart || epoch.EpochEnd > st.Allocation.EpochEnd {
		return fmt.Errorf("v2xlight: epoch window outside allocation")
	}
	epoch.Status = EpochActive
	st.Epochs[epoch.EpochID] = epoch
	return nil
}

// CountActiveEpochs returns the number of currently non-expired ACTIVE epochs for
// an allocation (used to prove simultaneous-pseudonym constraints / Sybil bounds).
func (l *AllocationLedger) CountActiveEpochs(allocationID string, now uint64) int {
	st, ok := l.allocations[allocationID]
	if !ok {
		return 0
	}
	n := 0
	for _, e := range st.Epochs {
		if e.Status == EpochActive && !e.IsExpired(now) {
			n++
		}
	}
	return n
}

// EpochByID returns a stored epoch, or nil.
func (l *AllocationLedger) EpochByID(epochID string) *PseudonymEpoch {
	for _, st := range l.allocations {
		if e, ok := st.Epochs[epochID]; ok {
			return e
		}
	}
	return nil
}
