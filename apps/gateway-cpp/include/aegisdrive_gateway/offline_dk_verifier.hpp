#pragma once

// offline_dk_verifier.hpp - C++ Gateway Offline Digital Key verifier (RM2-08C).
//
// This is the production vehicle-side counterpart of the Go reference
// ReferenceOfflineGateway (RM2-08B). It performs the FULL offline decision for a
// bounded offline Digital Key lease with NO Cloud API / Redis / MySQL / Besu RPC
// during the decision (RM2_P2_SEQUENCING_FULL_CLOSURE 3, D2 60, Decision I).
//
// The decision semantics are FROZEN and byte-for-byte identical to the Go
// reference (reason codes are the protocol contract — a conformance test proves
// the C++ verifier produces the same reason for the same inputs). Steps:
//   0. lease must be ACTIVE
//   1. requester matches the lease binding triple (lease/device/vehicle/gateway)
//   2. request signed by the device key (low-S ECDSA-P256, P-256 allowlist)
//   3. binding digest recomputed and compared
//   4. authority checkpoint matches (local re-verify)
//   5. validity window
//   6. allowed action
//   7. use budget
//   8. slot / anti-replay: counter strictly greater than highest consumed, and
//      (lease, sequence) not already consumed
//
// SCOPE BOUNDARY: this card (08C) delivers the Verifier + the consume / reject-
// replay ledger interface + GatewayReceipt generation producer-side. The durable
// crash-safe persistent store is RM2-08D; the dual-receipt DeviceReceipt+/
// reconciliation is RM2-08E/08F. This module does not claim those.

#include <string>
#include <vector>

#include <cstdint>

namespace aegisdrive {
namespace offline {

// Frozen protocol schema version (matches ReferenceProtocolVersion = "v1").
const std::string kReferenceProtocolVersion = "v1";

// Verdict reason codes (protocol contract - identical to the Go reference).
const char kReasonOk[]                 = "ALLOW";
const char kReasonUnknownLease[]       = "LEASE_NOT_FOUND";
const char kReasonLeaseStatus[]        = "LEASE_NOT_ACTIVE";
const char kReasonRequestSignature[]   = "REQ_SIGNATURE_INVALID";
const char kReasonKeyResolution[]      = "DEVICE_KEY_UNRESOLVED";
const char kReasonBindingMismatch[]    = "BINDING_MISMATCH";
const char kReasonCheckpointMismatch[] = "CHECKPOINT_MISMATCH";
const char kReasonOutsideValidity[]    = "OUTSIDE_VALIDITY";
const char kReasonActionNotAllowed[]   = "ACTION_NOT_ALLOWED";
const char kReasonBudgetExhausted[]    = "USE_BUDGET_EXHAUSTED";
const char kReasonCounterRollback[]    = "COUNTER_ROLLBACK_DENIED";
const char kReasonSlotReplay[]         = "SLOT_REPLAY_DENIED";

// Offline-capable bounded lease (mirrors the relevant offline_dk_leases row
// fields that a Gateway carries locally; RM2-08A up90).
struct OfflineLease {
    std::string lease_id;
    std::string device_id;
    std::string vehicle_id;
    std::string gateway_id;
    std::string binding_digest;            // hex (with or without 0x prefix)
    std::string authority_checkpoint_id;   // hex (with or without 0x prefix)
    std::vector<std::string> allowed_actions;
    std::int64_t validity_start_unix;      // seconds
    std::int64_t validity_end_unix;
    std::int64_t remaining_use_count;
    std::int64_t max_use_count;
    std::int64_t capability_epoch_at_issue;
    std::int64_t trust_epoch_at_issue;
    std::string status;                    // "ACTIVE" / ...
};

// Signed offline use request bound to a lease and a slot (D2 63).
struct OfflineUseRequest {
    std::string protocol_version;
    std::string request_id;
    std::string lease_id;
    std::uint32_t sequence_no;
    std::uint64_t counter;                 // monotonic, strictly increasing
    std::string device_id;
    std::string vehicle_id;
    std::string gateway_id;
    std::string action;
    std::string nonce;
    std::string authority_checkpoint_id;
    std::string payload_digest;
    std::int64_t requested_at_unix;        // unix seconds
    std::vector<unsigned char> signature;  // DER-encoded low-S ECDSA-P256
};

// Locally-persisted offline consumption state. A Gateway persists this in local
// durable storage (08D ships the crash-safe store; here it is a plain struct so
// the decision is closed-form and unit-testable).
struct ConsumptionLedger {
    std::uint64_t highest_consumed_counter = 0;
    // consumed (lease|sequence) markers - the sequence is carried in the key.
    std::vector<std::pair<std::string, std::uint32_t>> consumed_sequences;
};

// Offline request signature verification result bundle (device key resolution is
// passed in by the caller: the Gateway resolves the device public key from its
// locally-carried credential, never from the Cloud API offline).
struct DevicePublicKey {
    std::vector<unsigned char> x;  // 32-byte big-endian P-256 coordinate
    std::vector<unsigned char> y;
    bool present = false;
};

// Verdict structure (mirrors the Go reference Verdict).
struct Verdict {
    bool allow = false;
    std::string reason_code;
    std::string lease_id;
    std::int64_t verified_at_unix = 0;
};

// Type of the device-key resolver the Gateway supplies at construction.
using DeviceKeyResolver = DevicePublicKey (*)(const std::string& device_id);

// Offline Digital Key Verifier (stateless; all state is passed per call so it is
// trivially deterministic and serves any lease).
class OfflineDkVerifier {
 public:
    explicit OfflineDkVerifier(DeviceKeyResolver resolve);

    // The frozen 8-step offline decision. No cloud/network dependency.
    Verdict verify_offline_use(const OfflineLease& lease,
                               const OfflineUseRequest& req,
                               const ConsumptionLedger& ledger,
                               std::int64_t now_unix) const;

 private:
    DeviceKeyResolver resolve_key_;
};

// Canonical bytes+/digest a device signs for an offline use request. The JSON
// field names and ordering are FROZEN (byte-for-byte) so the C++ verifier and the
// Go reference derive THE SAME digest for the same request. Returns the 32-byte
// SHA-256 digest.
std::vector<unsigned char> request_signing_digest(const OfflineUseRequest& req);

// Verify the request signature (low-S ECDSA-P256, DER-encoded) against the
// device public key and the canonical signing digest. Matches the Go reference
// verify (P-256 allowlist, low-S mandatory).
bool verify_request_signature(const DevicePublicKey& key,
                              const OfflineUseRequest& req);

// Record a consumed slot in the ledger after an ALLOW. Idempotent per
// (lease, sequence); raises highest_consumed_counter. The durable store is 08D.
void mark_consumed(ConsumptionLedger& ledger, const std::string& lease_id,
                   std::uint32_t seq, std::uint64_t counter);

}  // namespace offline
}  // namespace aegisdrive
