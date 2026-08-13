package keri

import (
	"fmt"
	"strconv"
	"strings"
)

// Next-commitment primitives (ADR-011 G3-D).
//
// keripy 1.3.6 semantics (confirmed by Kever.exposeds + ntholder.satisfy):
//   - prior state pre-commits n = [digest(k1), digest(k2), ...] with threshold nt
//   - a rotation's accepted signatures expose prior commitments via ondex
//     (in the restricted profile: ondex == index)
//   - prior.ntholder.satisfy(ondices) decides whether enough commitments were
//     exposed
//   - the per-slot commitment is Digest(new_key.qb64_bytes, code=prior_n[ondex].code)
//     — crypto agility: use the prior diger's own derivation code (Q2)

// ParseNextCommitments parses the n field of an event into commitments.
// Each element must be a qb64 digest string (current profile: code E).
// Malformed entries fail closed.
func ParseNextCommitments(n []string) ([]DigestCommitment, error) {
	out := make([]DigestCommitment, 0, len(n))
	for _, s := range n {
		if len(s) < 1 {
			return nil, fmt.Errorf("keri: empty next-commitment entry")
		}
		code := s[:1]
		switch code {
		case "E": // Blake3-256 digest (profile-supported)
		default:
			return nil, &ErrUnsupportedMaterial{Code: code}
		}
		if len(s) != 44 {
			return nil, fmt.Errorf("keri: next-commitment length %d != 44", len(s))
		}
		out = append(out, DigestCommitment{QB64: s, Code: code})
	}
	return out, nil
}

// ParseNextThreshold parses nt (defaults to "1" if absent in profile).
// nt="0" is legal when there are no next commitments (last rotation in chain);
// keripy Kever accepts nt=0 (empty ndigers). (G3 differential evidence:
// rot events without ndigs carry nt=0 and are ACCEPTED by keripy 1.3.6.)
func ParseNextThreshold(ntRaw interface{}) (Threshold, error) {
	switch v := ntRaw.(type) {
	case string:
		if v == "" {
			return ParseThreshold("1")
		}
		if v == "0" {
			return Threshold{Sith: "0", Value: 0}, nil
		}
		return ParseThreshold(v)
	case nil:
		return ParseThreshold("1")
	default:
		return Threshold{}, &ErrUnsupportedThreshold{Sith: fmt.Sprintf("%v", v)}
	}
}

// CommitmentMatches reports whether newKeyQB64 satisfies the prior commitment
// at ndiger using the ndiger's own code (Q2 crypto-agility rule).
func CommitmentMatches(ndiger DigestCommitment, newKeyQB64 string) (bool, error) {
	if ndiger.Code != "E" {
		return false, &ErrUnsupportedMaterial{Code: ndiger.Code}
	}
	got, err := DigestFromBytes([]byte(newKeyQB64))
	if err != nil {
		return false, err
	}
	return got == ndiger.QB64, nil
}

// NextHolder evaluates whether exposed ondices satisfy a prior next threshold.
// Mirrors keripy coring.Tholder.satisfy(indices=ondices) for integer
// thresholds: at least `value` DISTINCT valid ondices must be present.
type NextHolder struct {
	Threshold Threshold
}

// Satisfy reports whether the distinct exposed ondices meet the threshold.
// Duplicate ondices count once (mirrors keripy duplicate-index defense).
func (h NextHolder) Satisfy(ondices []int) bool {
	seen := make(map[int]bool, len(ondices))
	for _, o := range ondices {
		seen[o] = true
	}
	return h.Threshold.Satisfied(int64(len(seen)))
}

// ParseNextThresholdString is a small helper for tests/evidence.
func ParseNextThresholdString(s string) (Threshold, error) {
	if strings.TrimSpace(s) == "" {
		return ParseThreshold("1")
	}
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return Threshold{}, &ErrUnsupportedThreshold{Sith: s}
	}
	return Threshold{Sith: s, Value: v}, nil
}
