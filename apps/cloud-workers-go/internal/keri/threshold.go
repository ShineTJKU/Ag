package keri

import (
	"fmt"
	"strconv"
	"strings"
)

// Signing threshold / Tholder subset (ADR-011 G2-C).
//
// keripy 1.3.6 coring.Tholder supports INTEGER thresholds only in the wire
// form the AegisDrive verifier uses: sith "1", "2", ... . Weighted threshold
// expressions (e.g. "1/2", "2/3") raise ValueError in keripy 1.3.6 and are
// therefore NOT_IMPLEMENTED in this profile — they fail closed with
// ErrUnsupportedThreshold (D-6). Threshold "0" is rejected by keripy
// ("Invalid sith = 0 less than 1") and is rejected here too.

// ErrUnsupportedThreshold indicates a threshold expression outside the profile
// (weighted / malformed / below 1).
type ErrUnsupportedThreshold struct{ Sith string }

func (e *ErrUnsupportedThreshold) Error() string {
	return fmt.Sprintf("keri: unsupported threshold expression %q (profile: integer >= 1)", e.Sith)
}

// Threshold is a parsed integer signing threshold.
type Threshold struct {
	Sith  string // original expression
	Value int64  // integer threshold
}

// ParseThreshold parses and validates a threshold expression.
func ParseThreshold(sith string) (Threshold, error) {
	if err := ValidateThresholdString(sith); err != nil {
		return Threshold{}, err
	}
	v, _ := strconv.ParseInt(sith, 10, 64)
	return Threshold{Sith: sith, Value: v}, nil
}

// ValidateThresholdString validates a threshold expression without parsing.
func ValidateThresholdString(sith string) error {
	if sith == "" {
		return &ErrUnsupportedThreshold{Sith: sith}
	}
	// integer only
	if !allDigits(sith) {
		return &ErrUnsupportedThreshold{Sith: sith}
	}
	v, err := strconv.ParseInt(sith, 10, 64)
	if err != nil {
		return &ErrUnsupportedThreshold{Sith: sith}
	}
	if v < 1 {
		return &ErrUnsupportedThreshold{Sith: sith}
	}
	return nil
}

// Satisfied reports whether nValid distinct signatures meet the threshold.
func (t Threshold) Satisfied(nValid int64) bool {
	return nValid >= t.Value
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return !strings.HasPrefix(s, "0") || s == "0"
}
