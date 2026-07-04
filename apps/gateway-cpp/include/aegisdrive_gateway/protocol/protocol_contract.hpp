// AegisDrive Protocol Contract v1 — C++ shared protocol primitives.
//
// This header is the authoritative C++ implementation of the contract defined
// in docs/architecture/aegisdrive_protocol_contract_v1.md. It MUST stay
// byte-for-byte compatible with the Go shared library in
// apps/cloud-api-go/internal/protocol/ and apps/cloud-workers-go/internal/protocol/.
//
// Covered primitives:
//   - CanonicalJSON  (RFC 8785 JCS subset: sorted keys, no whitespace)
//   - Fingerprint     (legacy AEGIS-ECDH-P256-SEC1 + standard SPKI-DER)
//   - Signature       (AEGIS-SIGN-V1 signing base + body hash)
//   - EvidenceHash    (payload_hash / event_hash / batch_root)
//   - Errors          (canonical error code constants)
//   - States          (Evidence / OTA / V2X / Digital Key / Command states)
//
// Qt does NOT implement protocol primitives; it only displays fields returned
// by the Gateway / Cloud API.
#pragma once

#include <cstdint>
#include <string>
#include <vector>

#include "../third_party/json.hpp"

namespace aegisdrive::protocol {

// ---------------------------------------------------------------------------
// §1 Protocol version constants
// ---------------------------------------------------------------------------
inline constexpr const char* kProtocolVersion   = "AEGIS-PROTOCOL-V1";
inline constexpr const char* kSignatureVersion  = "AEGIS-SIGN-V1";
inline constexpr const char* kEvidenceVersion   = "AEGIS-EVIDENCE-V1";
inline constexpr const char* kOTAVersion         = "AEGIS-OTA-V1";
inline constexpr const char* kV2XTrustVersion    = "AEGIS-V2X-TRUST-V1";
inline constexpr const char* kDigitalKeyVersion  = "AEGIS-DIGITAL-KEY-V1";
inline constexpr const char* kSignatureAlgorithmECDSA = "ECDSA-P256-SHA256";

// ---------------------------------------------------------------------------
// §3 Fingerprint algorithm identifiers
// ---------------------------------------------------------------------------
inline constexpr const char* kFingerprintAlgorithmSPKIDER       = "SHA256_SPKI_DER";
inline constexpr const char* kFingerprintAlgorithmAegisECDHP256 = "SHA256_AEGIS_ECDH_P256_SEC1";
inline constexpr const char* kPublicKeyFormatSPKIPem            = "SPKI_PEM";
inline constexpr const char* kPublicKeyFormatAegisECDHP256SEC1  = "AEGIS_ECDH_P256_SEC1_BASE64";
inline constexpr const char* kGatewayPublicKeyPrefix            = "AEGIS-ECDH-P256:";

// ---------------------------------------------------------------------------
// §5 Request signature header names
// ---------------------------------------------------------------------------
inline constexpr const char* kHeaderProtocolVersion = "X-Aegis-Protocol-Version";
inline constexpr const char* kHeaderVehicleID       = "X-Aegis-Vehicle-Id";
inline constexpr const char* kHeaderGatewayID       = "X-Aegis-Gateway-Id";
inline constexpr const char* kHeaderIdentityID      = "X-Aegis-Identity-Id";
inline constexpr const char* kHeaderKeyID           = "X-Aegis-Key-Id";
inline constexpr const char* kHeaderTimestamp       = "X-Aegis-Timestamp";
inline constexpr const char* kHeaderNonce           = "X-Aegis-Nonce";
inline constexpr const char* kHeaderBodyHash        = "X-Aegis-Body-Hash";
inline constexpr const char* kHeaderSignature       = "X-Aegis-Signature";
inline constexpr const char* kHeaderSigAlgorithm    = "X-Aegis-Signature-Algorithm";

// ---------------------------------------------------------------------------
// §8 Evidence hash constants
// ---------------------------------------------------------------------------
inline constexpr const char* kFirstEventPrevHash = "-";

// ---------------------------------------------------------------------------
// §12 Canonical error codes
// ---------------------------------------------------------------------------
inline constexpr const char* kErrProfileNotActive            = "PROFILE_NOT_ACTIVE";
inline constexpr const char* kErrPublicKeyConflict            = "PUBLIC_KEY_CONFLICT";
inline constexpr const char* kErrGatewayIDConflict            = "GATEWAY_ID_CONFLICT";
inline constexpr const char* kErrGatewayPublicKeyMismatch     = "GATEWAY_PUBLIC_KEY_MISMATCH";
inline constexpr const char* kErrProofOfPossessionFailed      = "PROOF_OF_POSSESSION_FAILED";
inline constexpr const char* kErrSignatureInvalid             = "SIGNATURE_INVALID";
inline constexpr const char* kErrNonceReplay                  = "NONCE_REPLAY";
inline constexpr const char* kErrVehicleRevoked               = "VEHICLE_REVOKED";
inline constexpr const char* kErrTrustRestricted              = "TRUST_RESTRICTED";
inline constexpr const char* kErrV2XParticipationDenied       = "V2X_PARTICIPATION_DENIED";
inline constexpr const char* kErrDigitalKeyExpired            = "AUTH_EXPIRED";
inline constexpr const char* kErrDigitalKeyRevoked            = "AUTH_REVOKED";
inline constexpr const char* kErrOTAManifestInvalid           = "OTA_MANIFEST_INVALID";
inline constexpr const char* kErrOTAHashMismatch              = "OTA_HASH_MISMATCH";
inline constexpr const char* kErrEvidenceHashChainBroken      = "EVIDENCE_HASH_CHAIN_BROKEN";
inline constexpr const char* kErrAnchorReceiptPending         = "ANCHOR_RECEIPT_PENDING";
inline constexpr const char* kErrChainUnavailable             = "CHAIN_UNAVAILABLE";

// ---------------------------------------------------------------------------
// §7.2 OTA phases
// ---------------------------------------------------------------------------
inline constexpr const char* kOTAPhaseInit               = "INIT";
inline constexpr const char* kOTAPhaseProfileFetched     = "PROFILE_FETCHED";
inline constexpr const char* kOTAPhaseManifestFetched    = "MANIFEST_FETCHED";
inline constexpr const char* kOTAPhaseManifestVerified   = "MANIFEST_VERIFIED";
inline constexpr const char* kOTAPhaseChunkDownloading   = "CHUNK_DOWNLOADING";
inline constexpr const char* kOTAPhaseChunkVerified      = "CHUNK_VERIFIED";
inline constexpr const char* kOTAPhasePackageReassembled = "PACKAGE_REASSEMBLED";
inline constexpr const char* kOTAPhaseKeyGranted         = "KEY_GRANTED";
inline constexpr const char* kOTAPhaseDecrypted          = "DECRYPTED";
inline constexpr const char* kOTAPhaseInstalled          = "INSTALLED";
inline constexpr const char* kOTAPhaseEvidenceCreated    = "EVIDENCE_CREATED";
inline constexpr const char* kOTAPhaseAnchored           = "ANCHORED";
inline constexpr const char* kOTAPhaseFailed             = "FAILED";

// Legacy OTA phase aliases — pre-v1 names used by gateway_ota_runtime.cpp and
// OtaProcessPanel.qml. Kept here so the protocol library can normalize them to
// canonical v1 phases. The C++/Qt code has NOT been switched to canonical
// names yet — that switch requires a coordinated C++/Qt change and is PLANNED
// for the next round.
//
// LEGACY_COMPAT: do not use these in new code. Use kOTAPhase* canonical
// constants. MapOTAPhaseLegacyAlias translates old → new.
inline constexpr const char* kOTAPhaseLegacyManifestFetch     = "MANIFEST_FETCH";
inline constexpr const char* kOTAPhaseLegacyChunkDownload     = "CHUNK_DOWNLOAD";
inline constexpr const char* kOTAPhaseLegacyPackageReassembly = "PACKAGE_REASSEMBLY";
inline constexpr const char* kOTAPhaseLegacyKeyGrant          = "KEY_GRANT";
inline constexpr const char* kOTAPhaseLegacyDecrypt           = "DECRYPT";

// MapOTAPhaseLegacyAlias maps a legacy pre-v1 OTA phase name to the canonical
// v1 phase. Canonical names are returned unchanged. Unknown names are returned
// as-is so unknown future phases surface during review.
std::string MapOTAPhaseLegacyAlias(const std::string& phase);

// ---------------------------------------------------------------------------
// §9.3 V2X service_status
// ---------------------------------------------------------------------------
inline constexpr const char* kV2XStatusActive               = "ACTIVE";
inline constexpr const char* kV2XStatusActiveWithMonitoring = "ACTIVE_WITH_MONITORING";
inline constexpr const char* kV2XStatusLimited              = "LIMITED";
inline constexpr const char* kV2XStatusIsolated             = "ISOLATED";
inline constexpr const char* kV2XStatusBanned               = "BANNED";

// ---------------------------------------------------------------------------
// §9.4 V2X canonical reason_code (13 codes)
// ---------------------------------------------------------------------------
inline constexpr const char* kV2XReasonConsensusRejected     = "V2X_CONSENSUS_REJECTED";
inline constexpr const char* kV2XReasonDeceptionDetected     = "V2X_DECEPTION_DETECTED";
inline constexpr const char* kV2XReasonReplayAttackDetected  = "REPLAY_DETECTED";
inline constexpr const char* kV2XReasonSpoofingDetected      = "SPOOFING_DETECTED";
inline constexpr const char* kV2XReasonFalseReport           = "FALSE_REPORT";
inline constexpr const char* kV2XReasonTrustScoreTooLow      = "TRUST_SCORE_TOO_LOW";
inline constexpr const char* kV2XReasonSubjectRevoked        = "SENDER_REVOKED";
inline constexpr const char* kV2XReasonSubjectBanned         = "SUBJECT_BANNED";
inline constexpr const char* kV2XReasonSubjectIsolated       = "SUBJECT_ISOLATED";
inline constexpr const char* kV2XReasonCandidateTTLExpired   = "CANDIDATE_TTL_EXPIRED";
inline constexpr const char* kV2XReasonThresholdNotMet       = "THRESHOLD_NOT_MET";
inline constexpr const char* kV2XReasonWeightThresholdNotMet = "WEIGHT_THRESHOLD_NOT_MET";
inline constexpr const char* kV2XReasonThresholdConfirmed    = "V2X_THRESHOLD_CONFIRMED";

// Vehicle-side-only codes (registered but not in the 13 cloud codes).
inline constexpr const char* kV2XReasonFreshnessCheckFailed = "FRESHNESS_CHECK_FAILED";

// ---------------------------------------------------------------------------
// §10.3 Digital Key events
// ---------------------------------------------------------------------------
inline constexpr const char* kDigitalKeyEventGranted          = "DIGITAL_KEY_GRANTED";
inline constexpr const char* kDigitalKeyEventBound            = "DIGITAL_KEY_BOUND";
inline constexpr const char* kDigitalKeyEventAccessAllowed    = "DIGITAL_KEY_ACCESS_ALLOWED";
inline constexpr const char* kDigitalKeyEventAccessDenied     = "DIGITAL_KEY_ACCESS_DENIED";
inline constexpr const char* kDigitalKeyEventExpired          = "AUTH_EXPIRED";
inline constexpr const char* kDigitalKeyEventRevoked          = "AUTH_REVOKED";
inline constexpr const char* kDigitalKeyEventReplayDetected   = "DIGITAL_KEY_REPLAY_DETECTED";
inline constexpr const char* kDigitalKeyEventEvidenceCreated  = "DIGITAL_KEY_EVIDENCE_CREATED";

// ---------------------------------------------------------------------------
// §11.2 Command states
// ---------------------------------------------------------------------------
inline constexpr const char* kCommandStatePending         = "PENDING";
inline constexpr const char* kCommandStateDelivering      = "DELIVERING";
inline constexpr const char* kCommandStateDelivered       = "DELIVERED";
inline constexpr const char* kCommandStateAcked           = "ACKED";
inline constexpr const char* kCommandStateRetryableFailed = "RETRYABLE_FAILED";
inline constexpr const char* kCommandStateFailed          = "FAILED";
inline constexpr const char* kCommandStateTimeout         = "TIMEOUT";

// ---------------------------------------------------------------------------
// §4 Canonical JSON
// ---------------------------------------------------------------------------

// CanonicalJSON serializes a nlohmann::json value into canonical JSON bytes
// following RFC 8785 JCS subset: object keys sorted by Unicode codepoint,
// no insignificant whitespace, UTF-8. The default nlohmann::json::dump() is
// NOT canonical because it preserves insertion order — use this instead for
// all hash inputs.
std::string CanonicalJSON(const nlohmann::json& value);

// ---------------------------------------------------------------------------
// §3 Fingerprint
// ---------------------------------------------------------------------------

// FingerprintFromAegisString computes the legacy fingerprint:
//   sha256_hex("AEGIS-ECDH-P256:" + base64(0x04 || X || Y))
// This MUST match the Go protocol.FingerprintFromAegisString and the existing
// C++ gateway_identity_manager.cpp::sha256_hex(public_key).
std::string FingerprintFromAegisString(const std::string& aegis_public_key);

// FingerprintFromPEM computes the standard v1 fingerprint from a PEM-encoded
// SPKI public key: sha256_hex(SPKI_DER). Returns empty string on parse error.
std::string FingerprintFromPEM(const std::string& pem);

// FingerprintPair is the (algorithm, fingerprint) tuple that MUST be compared
// together. Comparing fingerprint alone across algorithms is forbidden.
struct FingerprintPair {
    std::string algorithm;
    std::string fingerprint;

    bool operator==(const FingerprintPair& other) const {
        return algorithm == other.algorithm && fingerprint == other.fingerprint;
    }
    bool operator!=(const FingerprintPair& other) const { return !(*this == other); }
};

// ---------------------------------------------------------------------------
// §5 Request signature
// ---------------------------------------------------------------------------

// RequestSigningBase builds the AEGIS-SIGN-V1 canonical signing base:
//   method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce
// MUST match Go protocol.RequestSigningBase byte-for-byte.
std::string RequestSigningBase(const std::string& method,
                               const std::string& path,
                               const std::string& body_hash,
                               const std::string& vehicle_id,
                               const std::string& gateway_id,
                               const std::string& identity_id,
                               const std::string& timestamp,
                               const std::string& nonce);

// ProofOfPossessionSigningBase builds the enrollment PoP signing base:
//   vehicle_id|gateway_id|public_key_fingerprint|pairing_token|nonce
std::string ProofOfPossessionSigningBase(const std::string& vehicle_id,
                                         const std::string& gateway_id,
                                         const std::string& fingerprint,
                                         const std::string& pairing_token,
                                         const std::string& nonce);

// BodyHash computes sha256_hex(canonical_json(body)).
std::string BodyHash(const nlohmann::json& body);

// SHA256Hex is the shared lowercase-hex SHA256 helper.
std::string SHA256Hex(const std::string& data);
std::string SHA256Hex(const std::vector<unsigned char>& data);

// ---------------------------------------------------------------------------
// §8 Evidence hash
// ---------------------------------------------------------------------------

// PayloadHash computes sha256_hex(canonical_json(payload)).
std::string PayloadHash(const nlohmann::json& payload);

// EventHash computes the evidence event hash per contract §8.1:
//   sha256_hex(protocol_version|vehicle_id|gateway_id|event_type|
//              sequence_number|prev_event_hash|payload_hash)
std::string EventHash(const std::string& protocol_version,
                      const std::string& vehicle_id,
                      const std::string& gateway_id,
                      const std::string& event_type,
                      std::int64_t sequence_number,
                      const std::string& prev_event_hash,
                      const std::string& payload_hash);

// EventHashEntry is a (sequence_number, event_hash) pair for batch_root.
struct EventHashEntry {
    std::int64_t sequence_number;
    std::string event_hash;
};

// BatchRoot computes sha256_hex(join(sorted_by(seq, event_hash), "|")).
//
// NOTE: legacy linear concat-hash, NOT a Merkle tree. Kept for backward
// compatibility with historical evidence_batches. New code MUST use
// BuildMerkleTree / MerkleRoot for the true Merkle root.
std::string BatchRoot(const std::vector<EventHashEntry>& entries);

// ---------------------------------------------------------------------------
// §8.2 Merkle Tree (true standard Merkle Tree — distinct from legacy BatchRoot)
// ---------------------------------------------------------------------------
//
// Domain-separated prefixes (RFC 6962 style) prevent leaf vs internal ambiguity:
//   - leaf  node: sha256(0x00 || event_hash_bytes)
//   - inner node: sha256(0x01 || left_bytes || right_bytes)
//
// Odd nodes: duplicate-last. Single-leaf batch: root = leaf_hash.
// Empty batch: BuildMerkleTree returns empty root + false ok.
// Sort order: SequenceNumber ASC (same as legacy BatchRoot).
//
// MUST stay byte-for-byte compatible with the Go protocol.BuildMerkleTree etc.

// ProofNode is one sibling in a Merkle authentication path.
// is_left=true  -> sibling is on the left (current node is right child).
// is_left=false -> sibling is on the right (current node is left child).
struct ProofNode {
    std::string sibling_hash;
    bool is_left;
};

// MerkleLeafHash: sha256(0x00 || hex_decode(event_hash_hex)).
std::string MerkleLeafHash(const std::string& event_hash_hex);

// MerkleParentHash: sha256(0x01 || hex_decode(left) || hex_decode(right)).
std::string MerkleParentHash(const std::string& left_hex, const std::string& right_hex);

// MerkleTreeResult bundles the outputs of BuildMerkleTree.
struct MerkleTreeResult {
    std::string root;                 // empty if input empty
    std::vector<std::vector<std::string>> levels;  // levels[0]=leaves, back=[root]
    std::vector<std::string> leaf_hashes;
    bool ok;                          // false if input empty
};

// BuildMerkleTree builds the tree from entries (sorted by SequenceNumber ASC).
// Returns ok=false for empty input.
MerkleTreeResult BuildMerkleTree(const std::vector<EventHashEntry>& entries);

// GenerateMerkleProof returns the sibling path for leaf_index.
// ok=false on empty input or out-of-range index.
struct MerkleProofResult {
    std::vector<ProofNode> proof;
    bool ok;
};
MerkleProofResult GenerateMerkleProof(const std::vector<EventHashEntry>& entries,
                                      int leaf_index);

// VerifyMerkleProof hashes leaf up through proof and compares with root.
// Empty proof + leaf==root returns true (single-leaf batch).
bool VerifyMerkleProof(const std::string& leaf_hash_hex,
                       const std::vector<ProofNode>& proof,
                       const std::string& root_hex);

// VerifyBatch recomputes the Merkle root and compares with expected_root_hex.
struct VerifyBatchResult {
    bool ok;
    std::string recomputed_root;
};
VerifyBatchResult VerifyBatch(const std::vector<EventHashEntry>& entries,
                              const std::string& expected_root_hex);

// IsLegacyBatch returns true if merkle_root is empty or equals batch_root
// (i.e. the merkle_root field actually holds a legacy concat-hash).
bool IsLegacyBatch(const std::string& merkle_root, const std::string& batch_root);

// ---------------------------------------------------------------------------
// §9.5 V2X reason_code mapping
// ---------------------------------------------------------------------------

// MapV2XGatewayReasonCode maps a C++ vehicle-side reason_code to the canonical
// protocol code. Unknown codes are returned unchanged.
std::string MapV2XGatewayReasonCode(const std::string& gateway_code);

}  // namespace aegisdrive::protocol
