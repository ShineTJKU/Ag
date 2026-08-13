package keri

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// SerderKERI-compatible event parsing / validation (ADR-011 G2-A).
//
// This implements the AegisDrive KERI Verification Profile v1 event subset
// (icp / rot) with fail-closed schema validation, matching keripy 1.3.6
// SerderKERI behavior for the events the production verifier consumes.
// It is NOT a full KERI implementation (D-5/D-6).

// Supported ilks in the profile.
const (
	IlkInception   = "icp"
	IlkRotation    = "rot"
	IlkInteraction = "ixn" // parsed but only structurally validated (no signing-key semantics in profile yet)
)

// Event is a parsed KERI control event.
type Event struct {
	Raw     []byte                 // exact serialized bytes (verify message domain)
	KED     map[string]interface{} // parsed event dict (field order preserved by canonicalSerialize)
	Version string                 // v
	Ilk     string                 // t
	Digest  string                 // d
	AID     string                 // i
	Seq     int64                  // s
	Keys    []string               // k (controller key set)
	KT      string                 // kt (threshold expression string)
	Prior   string                 // p (empty for icp)
	Next    []string               // n (next-commitment digests)
}

// --- typed errors (fail-closed, distinguishable) ---

// ErrMalformedEvent indicates the raw bytes are not a valid KERI event envelope.
type ErrMalformedEvent struct{ Reason string }

func (e *ErrMalformedEvent) Error() string { return "keri: malformed event: " + e.Reason }

// ErrUnsupportedIlk indicates an ilk outside the profile subset.
type ErrUnsupportedIlk struct{ Ilk string }

func (e *ErrUnsupportedIlk) Error() string {
	return fmt.Sprintf("keri: unsupported ilk %q (profile: icp/rot)", e.Ilk)
}

// ErrInvalidSAID indicates the event digest does not match its content.
type ErrInvalidSAID struct{ Got, Want string }

func (e *ErrInvalidSAID) Error() string {
	return fmt.Sprintf("keri: SAID mismatch: got %s want %s", e.Got, e.Want)
}

// ParseEvent parses and validates a KERI event from raw bytes.
// The raw bytes are the exact serialization used for signature verification
// (serder.raw domain in keripy).
func ParseEvent(raw []byte) (*Event, error) {
	if len(raw) == 0 {
		return nil, &ErrMalformedEvent{Reason: "empty input"}
	}
	// Top-level must be a JSON object.
	var ked map[string]interface{}
	if err := json.Unmarshal(raw, &ked); err != nil {
		return nil, &ErrMalformedEvent{Reason: "invalid JSON: " + err.Error()}
	}
	if ked == nil {
		return nil, &ErrMalformedEvent{Reason: "top-level not an object"}
	}

	ev := &Event{Raw: raw, KED: ked}

	// v: version string
	v, ok := ked["v"].(string)
	if !ok || v == "" {
		return nil, &ErrMalformedEvent{Reason: "missing or non-string v"}
	}
	ev.Version = v
	if err := validateVersion(v); err != nil {
		return nil, err
	}

	// t: ilk
	t, ok := ked["t"].(string)
	if !ok || t == "" {
		return nil, &ErrMalformedEvent{Reason: "missing or non-string t"}
	}
	ev.Ilk = t
	switch t {
	case IlkInception, IlkRotation, IlkInteraction:
	default:
		return nil, &ErrUnsupportedIlk{Ilk: t}
	}

	// d: digest (must be a valid code-E SAID shape; content check below)
	d, ok := ked["d"].(string)
	if !ok || len(d) != 44 || !strings.HasPrefix(d, "E") {
		return nil, &ErrMalformedEvent{Reason: "missing or malformed d"}
	}
	ev.Digest = d

	// i: AID (code B/D identifier or code-E digest; at least qb64 non-empty)
	i, ok := ked["i"].(string)
	if !ok || i == "" || len(i) < 43 {
		return nil, &ErrMalformedEvent{Reason: "missing or malformed i"}
	}
	ev.AID = i

	// s: sequence number — KERI encodes it as a decimal string; must be integer
	sRaw, ok := ked["s"].(string)
	if !ok {
		return nil, &ErrMalformedEvent{Reason: "missing or non-string s"}
	}
	s, err := strconv.ParseInt(sRaw, 10, 64)
	if err != nil || s < 0 {
		return nil, &ErrMalformedEvent{Reason: "malformed s: " + sRaw}
	}
	ev.Seq = s
	if t == IlkInception && s != 0 {
		return nil, &ErrMalformedEvent{Reason: "inception must be sequence 0"}
	}
	if t != IlkInception && s <= 0 {
		return nil, &ErrMalformedEvent{Reason: "non-inception must have sequence >= 1"}
	}

	// k: controller key set (array of qb64; icp/rot require at least one;
	// ixn has NO k field per KERI spec — interactions do not change keys)
	kRaw, ok := ked["k"]
	if t == IlkInteraction {
		// ixn: no k/kt required; keys resolved from prior state by caller
		if ok {
			return nil, &ErrMalformedEvent{Reason: "ixn must not contain k"}
		}
	} else {
		if !ok {
			return nil, &ErrMalformedEvent{Reason: "missing k"}
		}
		kArr, ok := kRaw.([]interface{})
		if !ok || len(kArr) == 0 {
			return nil, &ErrMalformedEvent{Reason: "k must be a non-empty array"}
		}
		for _, ki := range kArr {
			ks, ok := ki.(string)
			if !ok || len(ks) != 44 {
				return nil, &ErrMalformedEvent{Reason: "k element must be 44-char qb64"}
			}
			ev.Keys = append(ev.Keys, ks)
		}
	}

	// kt: threshold expression (integer for profile; weighted fails closed)
	// ixn has no kt field (no key change).
	if t == IlkInteraction {
		ev.KT = "" // resolved from prior state by caller
	} else {
		kt, ok := ked["kt"].(string)
		if !ok {
			return nil, &ErrMalformedEvent{Reason: "missing kt"}
		}
		if err := ValidateThresholdString(kt); err != nil {
			return nil, err
		}
		ev.KT = kt
	}

	// p: prior event digest (icp has none/empty; rot must reference)
	if p, ok := ked["p"].(string); ok {
		ev.Prior = p
	} else if t != IlkInception {
		return nil, &ErrMalformedEvent{Reason: "missing p on non-inception"}
	}

	// n: next-commitment digests (optional; array of qb64)
	if nRaw, ok := ked["n"].([]interface{}); ok {
		for _, ni := range nRaw {
			if ns, ok := ni.(string); ok {
				ev.Next = append(ev.Next, ns)
			}
		}
	}

	// SAID content check: recompute over dummied-d serialization (G1).
	okSAID, err := SAIDVerify(ked)
	if err != nil {
		return nil, &ErrMalformedEvent{Reason: "SAID compute failed: " + err.Error()}
	}
	if !okSAID {
		return nil, &ErrInvalidSAID{Got: ev.Digest, Want: ""}
	}

	return ev, nil
}

// validateVersion checks the KERI version string. Profile accepts KERI10JSON
// (the oracle's actual version) and rejects structurally different versions.
func validateVersion(v string) error {
	// e.g. "KERI10JSON0000fd_"
	if !strings.HasPrefix(v, "KERI") {
		return &ErrMalformedEvent{Reason: "version missing KERI protocol prefix"}
	}
	if !strings.Contains(v, "JSON") {
		return &ErrUnsupportedIlk{Ilk: "version-serialization:" + v}
	}
	return nil
}
