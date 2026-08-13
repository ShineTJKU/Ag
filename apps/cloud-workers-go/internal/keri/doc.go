// Package keri implements the AegisDrive KERI Verification Profile v1
// (ADR-011). It provides the Go primitives and KEL transition engine needed
// to verify KERI control events (icp/rot/ixn) with controller indexed
// signatures, witness receipts, and recovery/fork rules.
//
// This is a BOUNDED profile, NOT a full KERI implementation:
//   - Supported: icp/rot/ixn, controller indexed signatures (integer kt/nt),
//     witness receipts (local profile), recovery/fork rules, SAID (Blake3-256).
//   - Unsupported semantics fail closed with UNSUPPORTED_* reasons
//     (e.g. fractional weighted thresholds are NOT_IMPLEMENTED).
//
// Crypto: standard library crypto/ed25519 + github.com/zeebo/blake3.
// The CESR/qb64 material decoding, derivation-code dispatch, indexed-signature
// metadata, threshold evaluation, and SAID canonicalization are implemented
// here; no cryptographic algorithm is re-invented.
package keri

// Version is the profile version identifier.
const Version = "aegisdrive-keri-verification-profile-v1"
