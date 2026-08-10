#pragma once

// ecdsa_p256_verify.hpp — self-contained, dependency-free ECDSA-P256 strict
// signature VERIFICATION for the AegisDrive C++ Gateway Offline DK Verifier
// (RM2-08C).
//
// Why a self-contained verifier (not OpenSSL/BCrypt):
//   * The offline Digital Key decision must run fully offline with NO Cloud
//     API / Redis / MySQL / Besu RPC (RM2_P2_SEQUENCING_FULL_CLOSURE 3, D2
//     60, Decision I). A vehicle-side verifier must not depend on a runtime
//     crypto service that could be missing or misbehave offline.
//   * Cross-language determinism: the Go reference (RM2-08B) verifies a fixed
//     request against this exact profile (P-256 allowlist, low-S mandatory,
//     DER-encoded signature). This module reproduces the SAME verification
//     decision, so the C++ Gateway is conformance-testable against the frozen
//     reference (reason codes are the protocol contract).
//   * Pure linear-time field arithmetic of ECDSA-P256 verification — small,
//     auditable, runs identically on Windows (MSVC) and Linux (g++).
//
// SECURITY PROFILE (matches the frozen RM2-08B reference posture):
//   * Algorithm allowlist: P-256 ONLY (no fallback curve).
//   * low-S MANDATORY: a signature whose S > n/2 is rejected outright
//     (team rule: HIGH-S DENY) — verifier-side twin enforcement.
//   * r,s must fall in [1, n-1]; public key must be on curve and not infinity.
//
// The internal Montgomery-arithmetic P-256 field math is deterministic and is
// unit-tested against independently-generated known-answer vectors (pure
// Python re-implementation, not this code path).

#include <vector>

namespace aegisdrive {
namespace offline {

// Verify a DER-encoded low-S ECDSA-P256 signature over a 32-byte digest.
//   digest  - exactly 32 bytes (SHA-256 of the canonical request).
//   pub_x   - P-256 public key x coordinate, 32-byte big-endian.
//   pub_y   - P-256 public key y coordinate, 32-byte big-endian.
//   sig_der - ASN.1 DER SEQUENCE { INTEGER r, INTEGER s }.
// Returns true iff pub key is on curve, DER parses to 1<=r,s<=n-1, s<=n/2,
// and ECDSA verification over `digest` succeeds.
bool verify_low_s_ecdsa_p256(const unsigned char* digest,
                             const unsigned char* pub_x,
                             const unsigned char* pub_y,
                             const std::vector<unsigned char>& sig_der);

}  // namespace offline
}  // namespace aegisdrive
