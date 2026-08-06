package workloadbinding

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// FingerprintOf derives the deterministic hex SHA-256 fingerprint of a public
// key material string (matching packages/lifecycle convention).
func FingerprintOf(pubKeyMaterial string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(pubKeyMaterial)))
	return hex.EncodeToString(sum[:])
}

// WorkloadStore is the persistence contract for the service identity objects.
// Implementations are expected to be transactional so that a workload binding
// and its initial capability are created atomically.
type WorkloadStore interface {
	LoadOrganization(orgID string) (*OrganizationIdentity, error)
	SaveOrganization(o *OrganizationIdentity) error
	LoadServiceBinding(bindingID string) (*ServiceBinding, error)
	SaveServiceBinding(b *ServiceBinding) error
	LoadWorkloadInstance(instanceID string) (*WorkloadInstance, error)
	SaveWorkloadInstance(w *WorkloadInstance) error
	LoadCapability(capabilityID string) (*CapabilityEpoch, error)
	SaveCapability(c *CapabilityEpoch) error
	// LoadKnownSequences returns the last sequence_number seen for the caller
	// binding, plus the set of seen nonces. This supports the nonce-unused and
	// sequence-no-rollback checks (§70.3). The returned map is a snapshot.
	LoadCallerState(bindingID string) (*CallerState, error)
	// SaveCallerState records a seen nonce + advanced sequence (monotonic).
	SaveCallerState(bindingID string, state *CallerState) error
	// FindActiveInstanceByBinding returns the single ACTIVE workload instance
	// registered under a binding.
	FindActiveInstanceByBinding(bindingID string) (*WorkloadInstance, error)
	// FindCapabilityByBindingEpoch returns the capability for a binding at a
	// given epoch (exact match).
	FindCapabilityByBindingEpoch(bindingID string, epoch uint64) (*CapabilityEpoch, error)
}

// CallerState tracks the anti-replay / sequence state for a caller binding.
type CallerState struct {
	BindingID         string
	LastSequence      uint64
	SeenNonces        map[string]bool
	LastTimestampUnix int64
}

type memoryWorkloadStore struct {
	orgs         map[string]*OrganizationIdentity
	bindings     map[string]*ServiceBinding
	instances    map[string]*WorkloadInstance
	capabilities map[string]*CapabilityEpoch
	callerState  map[string]*CallerState
}

func (s *memoryWorkloadStore) LoadOrganization(id string) (*OrganizationIdentity, error) {
	o, ok := s.orgs[id]
	if !ok {
		return nil, fmt.Errorf("workloadbinding: organization %q not found", id)
	}
	c := *o
	return &c, nil
}
func (s *memoryWorkloadStore) SaveOrganization(o *OrganizationIdentity) error {
	c := *o
	s.orgs[o.OrganizationID] = &c
	return nil
}
func (s *memoryWorkloadStore) LoadServiceBinding(id string) (*ServiceBinding, error) {
	b, ok := s.bindings[id]
	if !ok {
		return nil, fmt.Errorf("workloadbinding: service binding %q not found", id)
	}
	c := *b
	return &c, nil
}
func (s *memoryWorkloadStore) SaveServiceBinding(b *ServiceBinding) error {
	c := *b
	s.bindings[b.ServiceBindingID] = &c
	return nil
}
func (s *memoryWorkloadStore) LoadWorkloadInstance(id string) (*WorkloadInstance, error) {
	w, ok := s.instances[id]
	if !ok {
		return nil, fmt.Errorf("workloadbinding: workload instance %q not found", id)
	}
	c := *w
	return &c, nil
}
func (s *memoryWorkloadStore) SaveWorkloadInstance(w *WorkloadInstance) error {
	c := *w
	s.instances[w.WorkloadInstanceID] = &c
	return nil
}
func (s *memoryWorkloadStore) LoadCapability(id string) (*CapabilityEpoch, error) {
	c, ok := s.capabilities[id]
	if !ok {
		return nil, fmt.Errorf("workloadbinding: capability %q not found", id)
	}
	cp := *c
	return &cp, nil
}
func (s *memoryWorkloadStore) SaveCapability(c *CapabilityEpoch) error {
	cp := *c
	s.capabilities[c.CapabilityID] = &cp
	return nil
}
func (s *memoryWorkloadStore) LoadCallerState(bindingID string) (*CallerState, error) {
	if st, ok := s.callerState[bindingID]; ok {
		c := *st
		c.SeenNonces = make(map[string]bool, len(st.SeenNonces))
		for k, v := range st.SeenNonces {
			c.SeenNonces[k] = v
		}
		return &c, nil
	}
	return &CallerState{BindingID: bindingID, SeenNonces: map[string]bool{}}, nil
}
func (s *memoryWorkloadStore) SaveCallerState(bindingID string, state *CallerState) error {
	c := *state
	c.SeenNonces = make(map[string]bool, len(state.SeenNonces))
	for k, v := range state.SeenNonces {
		c.SeenNonces[k] = v
	}
	s.callerState[bindingID] = &c
	return nil
}

// NewWorkloadStore returns an in-memory WorkloadStore.
func NewWorkloadStore() WorkloadStore {
	return &memoryWorkloadStore{
		orgs:         map[string]*OrganizationIdentity{},
		bindings:     map[string]*ServiceBinding{},
		instances:    map[string]*WorkloadInstance{},
		capabilities: map[string]*CapabilityEpoch{},
		callerState:  map[string]*CallerState{},
	}
}

// CreateOrganization registers an organization in ACTIVE status.
func CreateOrganization(store WorkloadStore, orgID, name string, epoch uint64) (*OrganizationIdentity, error) {
	if orgID == "" {
		return nil, ferr(ErrKindMissingField, "organization id required", "empty org id")
	}
	if _, err := store.LoadOrganization(orgID); err == nil {
		return nil, ferr(ErrKindUnknownOrganization, "organization already registered", "duplicate org "+orgID)
	}
	o := &OrganizationIdentity{OrganizationID: orgID, Name: name, Status: OrgActive, IdentityEpoch: epoch}
	if err := store.SaveOrganization(o); err != nil {
		return nil, fmt.Errorf("workloadbinding: save org: %w", err)
	}
	return o, nil
}

// BindService creates a ServiceBinding under an organization.
func BindService(store WorkloadStore, bindingID, orgID, serviceName, verifyPubKey string, epoch uint64) (*ServiceBinding, error) {
	if bindingID == "" || orgID == "" || serviceName == "" {
		return nil, ferr(ErrKindMissingField, "binding id, org id and service name required", "empty binding fields")
	}
	org, err := store.LoadOrganization(orgID)
	if err != nil {
		return nil, ferr(ErrKindUnknownOrganization, "unknown organization", err.Error())
	}
	if org.Status != OrgActive {
		return nil, ferr(ErrKindInactiveBinding, "organization is not active", "org status "+string(org.Status))
	}
	if _, err := store.LoadServiceBinding(bindingID); err == nil {
		return nil, ferr(ErrKindUnknownBinding, "binding already registered", "duplicate binding "+bindingID)
	}
	b := &ServiceBinding{
		ServiceBindingID:           bindingID,
		OrganizationID:             orgID,
		ServiceName:                serviceName,
		Status:                     ServiceBindingActive,
		VerificationKeyFingerprint: FingerprintOf(verifyPubKey),
		BindingEpoch:               epoch,
	}
	if err := store.SaveServiceBinding(b); err != nil {
		return nil, fmt.Errorf("workloadbinding: save binding: %w", err)
	}
	return b, nil
}

// RegisterWorkload creates a WorkloadInstance under a binding with the expected
// mTLS client subject DN (GAP-R6: issue side of the verify chain).
func RegisterWorkload(store WorkloadStore, instanceID, bindingID, instanceName, clientSubjectDN string) (*WorkloadInstance, error) {
	if instanceID == "" || bindingID == "" || instanceName == "" || clientSubjectDN == "" {
		return nil, ferr(ErrKindMissingField, "instance id, binding id, name and subject DN required", "empty workload fields")
	}
	b, err := store.LoadServiceBinding(bindingID)
	if err != nil {
		return nil, ferr(ErrKindUnknownBinding, "unknown service binding", err.Error())
	}
	if b.Status != ServiceBindingActive {
		return nil, ferr(ErrKindInactiveBinding, "service binding is not active", "binding status "+string(b.Status))
	}
	if _, err := store.LoadWorkloadInstance(instanceID); err == nil {
		return nil, ferr(ErrKindUnknownInstance, "workload already registered", "duplicate instance "+instanceID)
	}
	w := &WorkloadInstance{
		WorkloadInstanceID: instanceID,
		ServiceBindingID:   bindingID,
		InstanceName:       instanceName,
		ClientSubjectDN:    clientSubjectDN,
		Status:             WorkloadActive,
	}
	if err := store.SaveWorkloadInstance(w); err != nil {
		return nil, fmt.Errorf("workloadbinding: save instance: %w", err)
	}
	return w, nil
}

// GrantCapability creates an ACTIVE capability epoch for a workload instance.
// If ValidUntilUnix is in the past the capability is created revoked (fail closed).
func GrantCapability(store WorkloadStore, capabilityID, instanceID, bindingID string, typ CapabilityType, epoch uint64, scopeBitmap uint64, maxOps uint32, trustTier uint8, validUntilUnix int64, now time.Time) (*CapabilityEpoch, error) {
	if capabilityID == "" || instanceID == "" || bindingID == "" {
		return nil, ferr(ErrKindMissingField, "capability id, instance id and binding id required", "empty capability fields")
	}
	w, err := store.LoadWorkloadInstance(instanceID)
	if err != nil {
		return nil, ferr(ErrKindUnknownInstance, "unknown workload instance", err.Error())
	}
	if w.Status != WorkloadActive {
		return nil, ferr(ErrKindInactiveInstance, "workload instance is not active", "instance status "+string(w.Status))
	}
	if w.ServiceBindingID != bindingID {
		return nil, ferr(ErrKindCapabilityMissing, "capability binding does not match instance", "binding mismatch "+instanceID)
	}
	if _, err := store.LoadCapability(capabilityID); err == nil {
		return nil, ferr(ErrKindCapabilityMissing, "capability already registered", "duplicate capability "+capabilityID)
	}
	status := CapabilityActive
	if validUntilUnix != 0 && validUntilUnix <= now.Unix() {
		status = CapabilityRevoked
	}
	c := &CapabilityEpoch{
		CapabilityID:       capabilityID,
		WorkloadInstanceID: instanceID,
		BindingID:          bindingID,
		Type:               typ,
		Epoch:              epoch,
		ActionScopeBitmap:  scopeBitmap,
		MaximumOperations:  maxOps,
		RequiredTrustTier:  trustTier,
		ValidUntilUnix:     validUntilUnix,
		Status:             status,
	}
	if err := store.SaveCapability(c); err != nil {
		return nil, fmt.Errorf("workloadbinding: save capability: %w", err)
	}
	return c, nil
} // LoadWorkloadInstanceForBinding returns the active workload instance bound to a
// service binding. Because a WorkloadStore is a per-binding collection, this
// resolves the single ACTIVE instance registered under the binding.
func LoadWorkloadInstanceForBinding(store WorkloadStore, bindingID string) (*WorkloadInstance, error) {
	// In the in-memory store we keep a reverse index; the generic contract is a
	// listing method. For determinism we scan the instances that match the
	// binding and require exactly one.
	return store.FindActiveInstanceByBinding(bindingID)
}

// LoadCapabilityForBinding returns the ACTIVE capability epoch for a binding at
// the requested epoch. Only the capability whose Epoch matches is returned.
func LoadCapabilityForBinding(store WorkloadStore, bindingID string, epoch uint64) (*CapabilityEpoch, error) {
	return store.FindCapabilityByBindingEpoch(bindingID, epoch)
}
func (s *memoryWorkloadStore) FindActiveInstanceByBinding(bindingID string) (*WorkloadInstance, error) {
	found := []*WorkloadInstance{}
	for _, w := range s.instances {
		if w.ServiceBindingID == bindingID && w.Status == WorkloadActive {
			cp := *w
			found = append(found, &cp)
		}
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("workloadbinding: no active workload instance for binding %q", bindingID)
	}
	if len(found) > 1 {
		return nil, fmt.Errorf("workloadbinding: multiple active workload instances for binding %q", bindingID)
	}
	return found[0], nil
}

func (s *memoryWorkloadStore) FindCapabilityByBindingEpoch(bindingID string, epoch uint64) (*CapabilityEpoch, error) {
	for _, c := range s.capabilities {
		if c.BindingID == bindingID && c.Epoch == epoch {
			cp := *c
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("workloadbinding: no capability for binding %q at epoch %d", bindingID, epoch)
}
