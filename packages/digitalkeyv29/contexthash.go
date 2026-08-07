package digitalkeyv29

// ContextHasher is the s14.2 DigitalKeyContextHash builder. It produces the
// deterministic fingerprint bound to every offline-authentication message and
// receipts (M1..M3, s15). The action enters the context (63.2 #38), and the
// NFC/UWB proximity summary digest enters the context (63.2 #39).
type ContextHasher struct {
	slots            *UseSlot
	tv               *TrustViewRef
	action           Action
	proximityResult  string
	gatewayBindingID string
	capabilityEpoch  uint64
	policyVersion    uint32
	chainID          uint64
	checkpointID     string
}

// NewContextHasher builds a hasher over the referenced slot + trust view + the
// requested action. chainID/checkpointID/policyVersion come from the governing
// check point of the lease; caller passes them via setters if non-zero.
func NewContextHasher(slot *UseSlot, tv *TrustViewRef, action Action) *ContextHasher {
	return &ContextHasher{
		slots:  slot,
		tv:     tv,
		action: action,
	}
}

// WithGateway sets the gateway binding id entering the context.
func (c *ContextHasher) WithGateway(gatewayBindingID string) *ContextHasher {
	c.gatewayBindingID = gatewayBindingID
	return c
}

// WithChain sets chain id / checkpoint id / policy version for the context.
func (c *ContextHasher) WithChain(chainID uint64, checkpointID string, policyVersion uint32) *ContextHasher {
	c.chainID = chainID
	c.checkpointID = checkpointID
	c.policyVersion = policyVersion
	return c
}

// WithProximity binds the NFC/UWB proximity summary digest (result + session
// hash) into the context (63.2 #39). proximityResult (PASS/FAIL) and the raw
// session hash are both folded in.
func (c *ContextHasher) WithProximity(result string, sessionHash string) *ContextHasher {
	if result != "" {
		c.proximityResult = result
	}
	// The session hash itself is folded via the slot proximity field at Hash()
	// time; keep a local copy for distinction.
	c.slots.ProximityResult = result
	c.slots.ProximitySessionHashOverride = sessionHash
	return c
}

// Hash returns the deterministic DigitalKeyContextHash (s14.2).
func (c *ContextHasher) Hash() string {
	s := c.slots
	tv := c.tv
	req := string(c.action)
	if req == "" {
		req = string(ActionUnlock)
	}
	return hashToHex(func(h *hasher) {
		h.writeString("AEGIS:DK:AUTH:v1")
		if c.chainID != 0 {
			h.writeU64(c.chainID)
		} else {
			h.writeString("")
		}
		if c.checkpointID == "" {
			c.checkpointID = ""
		}
		h.writeString(c.checkpointID)
		h.writeString(s.GrantID)
		h.writeString(s.LeaseID)
		if tv != nil {
			h.writeString(tv.TrustDecisionID)
		} else {
			h.writeString("")
		}
		h.writeString(s.DeviceBindingID)
		h.writeString(s.VehicleID)
		h.writeString(c.gatewayBindingID)
		h.writeString(req)
		if c.capabilityEpoch != 0 {
			h.writeU64(c.capabilityEpoch)
		} else {
			h.writeU64(s.CapabilityEpoch)
		}
		h.writeU64(s.SlotEpoch)
		h.writeU32(s.SlotIndex)
		h.writeU32(c.policyVersion)
		h.writeString(s.PhoneNonce)
		h.writeString(s.VehicleNonce)
		h.writeString(s.PhoneEphemeral)
		h.writeString(s.VehicleEphemeral)
		h.writeU64(s.PhoneCounter)
		h.writeU64(s.VehicleCounter)
		h.writeString(s.ProximityMode)
		h.writeString(c.proximityResult)
		h.writeString(s.ProximitySessionHashOverride)
	})
}

// FinalActionContextHash folds the proximity session hash into the offline
// auth context (s14.2 FinalActionContextHash).
func FinalActionContextHash(ctxHash, proximitySessionHash string) string {
	return hashToHex(func(h *hasher) {
		h.writeString("AEGIS:DK:ACTION:v1")
		h.writeString(ctxHash)
		h.writeString(proximitySessionHash)
	})
}
