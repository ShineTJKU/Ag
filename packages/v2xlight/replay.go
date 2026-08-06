package v2xlight

// replay.go implements the V2X Replay / Counter / Chain checks (§33).
//
// Acceptance mappings (06 V-V2X): "Replay/Counter/Chain" (duplicate message_id,
// counter rollback, counter reuse, message-chain fork) all enforced here. A
// replayed/rolled-back/forking message is failed closed and the Realtime record
// carries the structured reason code (canonical error codes V2X_MESSAGE_REPLAY /
// V2X_SEQUENCE_ROLLBACK / V2X_MESSAGE_COUNTER_REUSE / V2X_MESSAGE_CHAIN_FORK).

// ReplayKey is the replay dedup key (§33.2):
//
//	ReplayKey = H(pseudonym_epoch_id || message_id || sequence_number || message_counter || payload_hash)
func ReplayKey(pseudonymEpochID, messageID string, sequenceNumber, messageCounter uint64, payloadHash string) (string, error) {
	if _, err := mustBytes32(pseudonymEpochID); err != nil {
		return "", err
	}
	if _, err := mustBytes32(messageID); err != nil {
		return "", err
	}
	if _, err := mustBytes32(payloadHash); err != nil {
		return "", err
	}
	return h256("AEGIS:V2X:REPLAY:v1",
		[]byte(pseudonymEpochID), []byte(messageID),
		u64be(sequenceNumber), u64be(messageCounter), []byte(payloadHash),
	), nil
}

// ReplayPolicy configures the local replay window.
type ReplayPolicy struct {
	MaxOutOfOrderWindow uint64 // max acceptable counter regression (sequence tolerance)
}

// DefaultReplayPolicy returns a conservative default (small out-of-order window).
func DefaultReplayPolicy() ReplayPolicy {
	return ReplayPolicy{MaxOutOfOrderWindow: 4}
}

// ReplayTracker keeps per-epoch state: seen replay keys, highest sequence per
// epoch, and the chain head / fork set per epoch.
type ReplayTracker struct {
	policy ReplayPolicy
	// epoch -> highest monotonically-declared message_counter for *verified* msgs
	highestCounter map[string]uint64
	// epoch -> set of payload_hash -> counter for fork detection by index reuse
	seenIndex map[string]map[uint64]string
	// replay keys already consumed
	seenKeys map[string]bool
	// open chain heads per epoch (previous-commitment heads)
	chainHeads map[string]map[string]bool
}

func NewReplayTracker(policy ReplayPolicy) *ReplayTracker {
	return &ReplayTracker{
		policy:         policy,
		highestCounter: map[string]uint64{},
		seenIndex:      map[string]map[uint64]string{},
		seenKeys:       map[string]bool{},
		chainHeads:     map[string]map[string]bool{},
	}
}

// Check performs the full replay/counter/chain evaluation for a received message.
// Returns:
//   - ReplayFresh on first-time valid counter (advances state).
//   - ReplayDuplicate if the exact ReplayKey was already seen.
//   - ReplayCounterRollback if counter regressed beyond the out-of-order window.
//   - ReplayCounterReuse if an index was already signed to a different payload
//     in this epoch (index reuse = chain fork candidate).
//   - ReplayChainFork if previous_commitment points to a non-head (fork).
//
// It is the caller's responsibility to persist the resulting Realtime record.
func (t *ReplayTracker) Check(pseudonymEpochID, messageID string, sequenceNumber, messageCounter uint64, payloadHash, previousCommitment string, nowWindowEnd uint64) ReplayStatus {
	key, err := ReplayKey(pseudonymEpochID, messageID, sequenceNumber, messageCounter, payloadHash)
	if err != nil {
		return ReplayChainFork // fail-closed on malformed replay key
	}
	if t.seenKeys[key] {
		return ReplayDuplicate
	}
	// counter index reuse detection
	if m, ok := t.seenIndex[pseudonymEpochID]; ok {
		if priorPayload, ex := m[sequenceNumber]; ex && priorPayload != payloadHash {
			return ReplayCounterReuse
		}
	}
	// counter rollback detection
	if hi, ok := t.highestCounter[pseudonymEpochID]; ok && messageCounter+uint64(t.policy.MaxOutOfOrderWindow) < hi {
		return ReplayCounterRollback
	}
	// chain head / fork detection: previousCommitment must be in the open-head set
	// unless it is the first message of the epoch (empty previous commitment).
	if previousCommitment != "" {
		heads := t.chainHeads[pseudonymEpochID]
		if !heads[previousCommitment] {
			return ReplayChainFork
		}
		// advance: remove the consumed head, add this message as new head
		delete(heads, previousCommitment)
		heads[messageID] = true
		t.chainHeads[pseudonymEpochID] = heads
	} else {
		if t.chainHeads[pseudonymEpochID] == nil {
			t.chainHeads[pseudonymEpochID] = map[string]bool{}
		}
		t.chainHeads[pseudonymEpochID][messageID] = true
	}
	// commit state
	t.seenKeys[key] = true
	if m, ok := t.seenIndex[pseudonymEpochID]; ok {
		m[sequenceNumber] = payloadHash
	} else {
		t.seenIndex[pseudonymEpochID] = map[uint64]string{sequenceNumber: payloadHash}
	}
	if messageCounter > t.highestCounter[pseudonymEpochID] {
		t.highestCounter[pseudonymEpochID] = messageCounter
	}
	return ReplayFresh
}

// HighestCounter returns the highest committed message counter for an epoch.
func (t *ReplayTracker) HighestCounter(epochID string) uint64 { return t.highestCounter[epochID] }
