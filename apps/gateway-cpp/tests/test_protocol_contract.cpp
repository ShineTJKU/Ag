// Protocol Contract v1 — C++ parity tests.
//
// These tests verify that the C++ shared protocol library produces output
// byte-for-byte identical to the Go shared library
// (apps/cloud-api-go/internal/protocol/). The expected values are hardcoded
// from running the Go tests so any drift is caught immediately.
#include "aegisdrive_gateway/protocol/protocol_contract.hpp"

#include <cassert>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

namespace {

int g_failures = 0;

#define CHECK_EQ(actual, expected)                                          \
    do {                                                                   \
        const std::string a = (actual);                                    \
        const std::string e = (expected);                                  \
        if (a != e) {                                                      \
            std::cerr << "FAIL " << __FILE__ << ":" << __LINE__            \
                      << " " << #actual << "=[" << a << "] expected ["     \
                      << e << "]\n";                                       \
            ++g_failures;                                                  \
        }                                                                  \
    } while (0)

// CHECK_TRUE asserts a boolean condition; used by Merkle tests for ok flags.
#define CHECK_TRUE(cond)                                                   \
    do {                                                                   \
        if (!(cond)) {                                                     \
            std::cerr << "FAIL " << __FILE__ << ":" << __LINE__            \
                      << " " << #cond << " is false\n";                    \
            ++g_failures;                                                  \
        }                                                                  \
    } while (0)

// CHECK_FALSE asserts a boolean condition is false.
#define CHECK_FALSE(cond) CHECK_TRUE(!(cond))

// makeMerkleHashes returns n synthetic 64-char hex event hashes, mirroring
// the Go protocol_test.go makeHashes helper. The pattern is the same as the
// Go side so golden-vector inputs match byte-for-byte. Uses only valid hex
// chars (0-9, a-f) to satisfy strict hex validation.
std::vector<std::string> makeMerkleHashes(int n) {
    std::vector<std::string> out;
    out.reserve(n);
    const char* hexChars = "0123456789abcdef";
    for (int i = 0; i < n; i++) {
        std::string s(60, 'a');
        s += hexChars[(i / 16) % 16];
        s += hexChars[i % 16];
        s += "00";
        if (s.size() > 64) s = s.substr(0, 64);
        while (s.size() < 64) s += "0";
        out.push_back(s);
    }
    return out;
}

// makeMerkleEntries wraps makeMerkleHashes into EventHashEntry with 1-based
// sequence numbers, mirroring Go entriesFromHashes.
std::vector<aegisdrive::protocol::EventHashEntry> makeMerkleEntries(int n) {
    auto hashes = makeMerkleHashes(n);
    std::vector<aegisdrive::protocol::EventHashEntry> out;
    out.reserve(n);
    for (int i = 0; i < n; i++) {
        out.push_back({static_cast<std::int64_t>(i + 1), hashes[i]});
    }
    return out;
}

void test_canonical_json_key_order() {
    // Keys must be sorted by Unicode codepoint. Uppercase < lowercase in ASCII.
    nlohmann::json j;
    j["vehicle_id"] = "V1";
    j["alpha"] = 1;
    j["Zeta"] = "z";
    j["beta"] = true;
    j["gateway_id"] = "G1";
    std::string got = aegisdrive::protocol::CanonicalJSON(j);
    std::string want = R"({"Zeta":"z","alpha":1,"beta":true,"gateway_id":"G1","vehicle_id":"V1"})";
    CHECK_EQ(got, want);
}

void test_canonical_json_nested() {
    nlohmann::json j;
    j["outer"]["z"] = 1;
    j["outer"]["a"] = nlohmann::json::array({3, 1, 2});
    std::string got = aegisdrive::protocol::CanonicalJSON(j);
    // Array order preserved; object keys sorted.
    std::string want = R"({"outer":{"a":[3,1,2],"z":1}})";
    CHECK_EQ(got, want);
}

void test_request_signing_base_parity() {
    std::string got = aegisdrive::protocol::RequestSigningBase(
        "POST", "/api/v1/evidence", "abc123", "V1", "G1", "I1",
        "2026-07-01T00:00:00Z", "nonce1");
    std::string want = "POST|/api/v1/evidence|abc123|V1|G1|I1|2026-07-01T00:00:00Z|nonce1";
    CHECK_EQ(got, want);
}

void test_pop_signing_base_parity() {
    std::string got = aegisdrive::protocol::ProofOfPossessionSigningBase(
        "V1", "G1", "fp123", "token456", "nonce789");
    std::string want = "V1|G1|fp123|token456|nonce789";
    CHECK_EQ(got, want);
}

void test_body_hash_uses_canonical() {
    // Two semantically-equal bodies with different key insertion order must
    // hash identically because BodyHash canonicalizes first.
    nlohmann::json a, b;
    a["b"] = 2; a["a"] = 1;
    b["a"] = 1; b["b"] = 2;
    std::string ha = aegisdrive::protocol::BodyHash(a);
    std::string hb = aegisdrive::protocol::BodyHash(b);
    CHECK_EQ(ha, hb);
}

void test_fingerprint_from_aegis_string() {
    // Basic shape check: 64-char lowercase hex.
    std::string fp = aegisdrive::protocol::FingerprintFromAegisString("AEGIS-ECDH-P256:test");
    if (fp.size() != 64) {
        std::cerr << "FAIL fingerprint size " << fp.size() << " expected 64\n";
        ++g_failures;
    }
    for (char c : fp) {
        if (!((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f'))) {
            std::cerr << "FAIL fingerprint not lowercase hex: " << fp << "\n";
            ++g_failures;
            break;
        }
    }
}

// test_fingerprint_shared_fixture is the cross-language fixture test required
// by docs/protocols/gateway_profile_fingerprint.md §5 principle 5.
//
// Both Go (protocol_test.go::TestFingerprintSharedFixture_GoCppParity) and
// this C++ test use the SAME fixed inputs and assert the SAME pinned SHA256
// hex outputs. If either side drifts, the test fails. This proves Cloud and
// Gateway compute identical fingerprints for identical public key strings.
//
// The expected values are SHA256 of the input string, computed once via
// Python and pinned. Do NOT recompute at runtime — the whole point is to
// catch drift.
void test_fingerprint_shared_fixture() {
    // Fixture 1: simple deterministic input.
    {
        const std::string aegis = "AEGIS-ECDH-P256:test";
        const std::string expected = "be6e1fb389820160927b81b5241fe32c2a8b65c2a6c5638b800f1dfdaba105be";
        std::string got = aegisdrive::protocol::FingerprintFromAegisString(aegis);
        CHECK_EQ(got, expected);
    }
    // Fixture 2: realistic P-256 public key (from runtime/vehicles/VEH-OTA-RC1).
    {
        const std::string aegis = "AEGIS-ECDH-P256:BLj3GGTeF93P1AOvjt+eLjrS5cwhlQ5N4W/lZSIP5oW5rqZEEgt39fMi0vWkYWJ/ROu9xH8AqvXYZDThwgX0Ksc=";
        const std::string expected = "63dc9af5cc3e5bffbed29ed33e15f2fcc1756bc1617d0b5fdf3858c25a5ce72d";
        std::string got = aegisdrive::protocol::FingerprintFromAegisString(aegis);
        CHECK_EQ(got, expected);
    }
}

void test_event_hash_determinism() {
    std::string h1 = aegisdrive::protocol::EventHash(
        aegisdrive::protocol::kEvidenceVersion, "V1", "G1", "OTA_INSTALL",
        1, "-", "ph1");
    std::string h2 = aegisdrive::protocol::EventHash(
        aegisdrive::protocol::kEvidenceVersion, "V1", "G1", "OTA_INSTALL",
        1, "-", "ph1");
    CHECK_EQ(h1, h2);
    // Different sequence number → different hash.
    std::string h3 = aegisdrive::protocol::EventHash(
        aegisdrive::protocol::kEvidenceVersion, "V1", "G1", "OTA_INSTALL",
        2, "-", "ph1");
    if (h1 == h3) {
        std::cerr << "FAIL event_hash must change when sequence_number changes\n";
        ++g_failures;
    }
}

void test_batch_root_sorts_by_sequence() {
    std::vector<aegisdrive::protocol::EventHashEntry> entries = {
        {3, "h3"}, {1, "h1"}, {2, "h2"},
    };
    std::string root = aegisdrive::protocol::BatchRoot(entries);
    // Manually compute expected: sorted by seq → h1|h2|h3 → SHA256 hex.
    std::string joined = "h1|h2|h3";
    std::string want = aegisdrive::protocol::SHA256Hex(joined);
    CHECK_EQ(root, want);
}

void test_batch_root_empty() {
    std::string got = aegisdrive::protocol::BatchRoot({});
    CHECK_EQ(got, "");
}

void test_map_v2x_gateway_reason_code() {
    namespace P = aegisdrive::protocol;
    CHECK_EQ(P::MapV2XGatewayReasonCode("REPLAY_DETECTED"), P::kV2XReasonReplayAttackDetected);
    CHECK_EQ(P::MapV2XGatewayReasonCode("SENDER_REVOKED"), P::kV2XReasonSubjectRevoked);
    CHECK_EQ(P::MapV2XGatewayReasonCode("SENDER_UNTRUSTED"), P::kV2XReasonTrustScoreTooLow);
    CHECK_EQ(P::MapV2XGatewayReasonCode("CANDIDATE_TTL_EXPIRED"), P::kV2XReasonCandidateTTLExpired);
    CHECK_EQ(P::MapV2XGatewayReasonCode("THRESHOLD_NOT_MET"), P::kV2XReasonThresholdNotMet);
    CHECK_EQ(P::MapV2XGatewayReasonCode("V2X_THRESHOLD_CONFIRMED"), P::kV2XReasonThresholdConfirmed);
    CHECK_EQ(P::MapV2XGatewayReasonCode("FRESHNESS_CHECK_FAILED"), "FRESHNESS_CHECK_FAILED");
    CHECK_EQ(P::MapV2XGatewayReasonCode("UNKNOWN_FUTURE_CODE"), "UNKNOWN_FUTURE_CODE");
}

void test_map_ota_phase_legacy_alias() {
    namespace P = aegisdrive::protocol;
    std::cout << "  test_map_ota_phase_legacy_alias... ";
    // Legacy → canonical mapping.
    CHECK_EQ(P::MapOTAPhaseLegacyAlias(P::kOTAPhaseLegacyManifestFetch), P::kOTAPhaseManifestFetched);
    CHECK_EQ(P::MapOTAPhaseLegacyAlias(P::kOTAPhaseLegacyChunkDownload), P::kOTAPhaseChunkDownloading);
    CHECK_EQ(P::MapOTAPhaseLegacyAlias(P::kOTAPhaseLegacyPackageReassembly), P::kOTAPhasePackageReassembled);
    CHECK_EQ(P::MapOTAPhaseLegacyAlias(P::kOTAPhaseLegacyKeyGrant), P::kOTAPhaseKeyGranted);
    CHECK_EQ(P::MapOTAPhaseLegacyAlias(P::kOTAPhaseLegacyDecrypt), P::kOTAPhaseDecrypted);
    // Canonical names pass through unchanged.
    CHECK_EQ(P::MapOTAPhaseLegacyAlias(P::kOTAPhaseInit), P::kOTAPhaseInit);
    CHECK_EQ(P::MapOTAPhaseLegacyAlias(P::kOTAPhaseManifestFetched), P::kOTAPhaseManifestFetched);
    CHECK_EQ(P::MapOTAPhaseLegacyAlias(P::kOTAPhaseInstalled), P::kOTAPhaseInstalled);
    // Unknown phases pass through unchanged.
    CHECK_EQ(P::MapOTAPhaseLegacyAlias("UNKNOWN_FUTURE_PHASE"), "UNKNOWN_FUTURE_PHASE");
}

// =============================================================================
// Phase F4 — Merkle Tree parity tests
//
// These tests verify the C++ shared protocol library produces Merkle roots and
// proofs byte-for-byte identical to the Go shared library
// (apps/cloud-api-go/internal/protocol/merkle.go and merkle_golden_test.go).
// The pinned golden vector MUST match the Go pin; if either side drifts, the
// corresponding test fails.
// =============================================================================

// test_merkle_golden_vector_parity is the cross-language fixture test required
// by docs/protocols/evidence_integrity_contract.md §8. Both Go
// (merkle_golden_test.go::TestMerkleGoldenVector_PinnedForCppParity) and this
// C++ test use the SAME fixed 3-leaf input and assert the SAME pinned SHA256
// hex root and leaf hashes. Do NOT recompute at runtime — the whole point is
// to catch drift.
void test_merkle_golden_vector_parity() {
    namespace P = aegisdrive::protocol;
    std::vector<P::EventHashEntry> entries = {
        {1, "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
        {2, "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
        {3, "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
    };
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    // Pinned root — MUST match Go merkle_golden_test.go expectedRoot.
    const std::string expectedRoot =
        "4302585f6fcf39d6522f1a6d1699ed83b4bc99db7e8e6b58a89cc7a1e378d3aa";
    CHECK_EQ(tree.root, expectedRoot);
    // Pinned leaf hashes — MUST match Go expectedLeaves.
    CHECK_EQ(tree.leaf_hashes[0], "98522b22b5d3632464471b1ea2666eefd72e87d5813dde2206cbe74b4a32e063");
    CHECK_EQ(tree.leaf_hashes[1], "0575af6e77e9c30b5896a39d2ea992fd16de685037041f1172c4fabba20e17a0");
    CHECK_EQ(tree.leaf_hashes[2], "941754ed4c2a24d53cd935dc4f0bf8b8e8d835478abd6dc3dd203fb67ec9a57d");
}

// test_merkle_single_leaf: 1 event → root == leaf_hash, empty proof, verify true.
void test_merkle_single_leaf() {
    namespace P = aegisdrive::protocol;
    auto entries = makeMerkleEntries(1);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    CHECK_EQ(tree.root, tree.leaf_hashes[0]);
    if (tree.levels.size() != 1) {
        std::cerr << "FAIL single leaf: expected 1 level, got " << tree.levels.size() << "\n";
        ++g_failures;
    }
    P::MerkleProofResult pr = P::GenerateMerkleProof(entries, 0);
    CHECK_TRUE(pr.ok);
    if (!pr.proof.empty()) {
        std::cerr << "FAIL single leaf: expected empty proof, got " << pr.proof.size() << " nodes\n";
        ++g_failures;
    }
    CHECK_TRUE(P::VerifyMerkleProof(tree.leaf_hashes[0], pr.proof, tree.root));
}

// test_merkle_two_leaves: 2 events → standard left/right parent.
void test_merkle_two_leaves() {
    namespace P = aegisdrive::protocol;
    auto entries = makeMerkleEntries(2);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    std::string expectedRoot = P::MerkleParentHash(tree.leaf_hashes[0], tree.leaf_hashes[1]);
    CHECK_EQ(tree.root, expectedRoot);
    // proof for leaf 0: sibling is leaf 1 on the right (is_left=false)
    P::MerkleProofResult pr0 = P::GenerateMerkleProof(entries, 0);
    CHECK_TRUE(pr0.ok);
    if (pr0.proof.size() != 1) {
        std::cerr << "FAIL two leaves: expected 1 proof node, got " << pr0.proof.size() << "\n";
        ++g_failures;
    }
    if (!pr0.proof.empty()) {
        CHECK_EQ(pr0.proof[0].sibling_hash, tree.leaf_hashes[1]);
        CHECK_FALSE(pr0.proof[0].is_left);
    }
    CHECK_TRUE(P::VerifyMerkleProof(tree.leaf_hashes[0], pr0.proof, tree.root));
    // proof for leaf 1: sibling is leaf 0 on the left (is_left=true)
    P::MerkleProofResult pr1 = P::GenerateMerkleProof(entries, 1);
    CHECK_TRUE(pr1.ok);
    if (!pr1.proof.empty()) {
        CHECK_EQ(pr1.proof[0].sibling_hash, tree.leaf_hashes[0]);
        CHECK_TRUE(pr1.proof[0].is_left);
    }
    CHECK_TRUE(P::VerifyMerkleProof(tree.leaf_hashes[1], pr1.proof, tree.root));
}

// test_merkle_three_leaves_odd: 3 events → duplicate-last on leaf layer.
void test_merkle_three_leaves_odd() {
    namespace P = aegisdrive::protocol;
    auto entries = makeMerkleEntries(3);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    // leaf layer: 3 nodes; level 1: 2 nodes (parent(0,1), parent(2,2)); level 2: 1 root
    if (tree.levels.size() != 3) {
        std::cerr << "FAIL three leaves: expected 3 levels, got " << tree.levels.size() << "\n";
        ++g_failures;
    }
    if (tree.levels.size() == 3 && tree.levels[1].size() != 2) {
        std::cerr << "FAIL three leaves: level 1 expected 2 nodes, got " << tree.levels[1].size() << "\n";
        ++g_failures;
    }
    if (tree.levels.size() == 3) {
        std::string expectedL1_0 = P::MerkleParentHash(tree.leaf_hashes[0], tree.leaf_hashes[1]);
        std::string expectedL1_1 = P::MerkleParentHash(tree.leaf_hashes[2], tree.leaf_hashes[2]);
        CHECK_EQ(tree.levels[1][0], expectedL1_0);
        CHECK_EQ(tree.levels[1][1], expectedL1_1);
        std::string expectedRoot = P::MerkleParentHash(expectedL1_0, expectedL1_1);
        CHECK_EQ(tree.root, expectedRoot);
    }
    // verify all 3 proofs
    for (int i = 0; i < 3; i++) {
        P::MerkleProofResult pr = P::GenerateMerkleProof(entries, i);
        CHECK_TRUE(pr.ok);
        CHECK_TRUE(P::VerifyMerkleProof(tree.leaf_hashes[i], pr.proof, tree.root));
    }
}

// test_merkle_order_matters: same hashes different seq order → different root.
void test_merkle_order_matters() {
    namespace P = aegisdrive::protocol;
    auto h = makeMerkleHashes(3);
    std::vector<P::EventHashEntry> a = {
        {1, h[0]}, {2, h[1]}, {3, h[2]},
    };
    std::vector<P::EventHashEntry> b = {
        {1, h[2]}, {2, h[1]}, {3, h[0]},
    };
    P::MerkleTreeResult ta = P::BuildMerkleTree(a);
    P::MerkleTreeResult tb = P::BuildMerkleTree(b);
    CHECK_TRUE(ta.ok);
    CHECK_TRUE(tb.ok);
    if (ta.root == tb.root) {
        std::cerr << "FAIL order_matters: different event order yielded same root " << ta.root << "\n";
        ++g_failures;
    }
}

// test_merkle_proof_verify: 4 leaves, every leaf proof verifies.
void test_merkle_proof_verify() {
    namespace P = aegisdrive::protocol;
    auto entries = makeMerkleEntries(4);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    for (int i = 0; i < 4; i++) {
        P::MerkleProofResult pr = P::GenerateMerkleProof(entries, i);
        CHECK_TRUE(pr.ok);
        CHECK_TRUE(P::VerifyMerkleProof(tree.leaf_hashes[i], pr.proof, tree.root));
    }
}

// test_merkle_proof_tamper_fails: tampering a proof sibling → verify fails.
void test_merkle_proof_tamper_fails() {
    namespace P = aegisdrive::protocol;
    auto entries = makeMerkleEntries(4);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    P::MerkleProofResult pr = P::GenerateMerkleProof(entries, 1);
    CHECK_TRUE(pr.ok);
    if (pr.proof.empty()) {
        std::cerr << "FAIL proof_tamper: empty proof\n";
        ++g_failures;
        return;
    }
    pr.proof[0].sibling_hash = std::string(64, '0');
    CHECK_FALSE(P::VerifyMerkleProof(tree.leaf_hashes[1], pr.proof, tree.root));
}

// test_merkle_leaf_tamper_fails: tampering the leaf hash → verify fails.
void test_merkle_leaf_tamper_fails() {
    namespace P = aegisdrive::protocol;
    auto entries = makeMerkleEntries(4);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    P::MerkleProofResult pr = P::GenerateMerkleProof(entries, 2);
    CHECK_TRUE(pr.ok);
    std::string tampered(64, 'f');
    if (tampered == tree.leaf_hashes[2]) tampered = std::string(64, 'e');
    CHECK_FALSE(P::VerifyMerkleProof(tampered, pr.proof, tree.root));
}

// test_merkle_empty_error: empty entries → ok=false.
void test_merkle_empty_error() {
    namespace P = aegisdrive::protocol;
    std::vector<P::EventHashEntry> empty;
    P::MerkleTreeResult tree = P::BuildMerkleTree(empty);
    CHECK_FALSE(tree.ok);
    P::MerkleProofResult pr = P::GenerateMerkleProof(empty, 0);
    CHECK_FALSE(pr.ok);
    P::VerifyBatchResult vb = P::VerifyBatch(empty, "abc");
    CHECK_FALSE(vb.ok);
}

// test_merkle_root_differs_from_batch_root: legacy batch_root (concat) !=
// true merkle_root for >1 events.
void test_merkle_root_differs_from_batch_root() {
    namespace P = aegisdrive::protocol;
    auto entries = makeMerkleEntries(3);
    std::string batchRoot = P::BatchRoot(entries);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    if (batchRoot == tree.root) {
        std::cerr << "FAIL root_differs: legacy batch_root must differ from true merkle_root for >1 events\n";
        ++g_failures;
    }
    if (batchRoot.empty() || tree.root.empty()) {
        std::cerr << "FAIL root_differs: roots should be non-empty\n";
        ++g_failures;
    }
}

// test_is_legacy_batch: empty or equal → legacy; distinct → not legacy.
void test_is_legacy_batch() {
    namespace P = aegisdrive::protocol;
    CHECK_TRUE(P::IsLegacyBatch("", "abc"));
    CHECK_TRUE(P::IsLegacyBatch("abc", "abc"));
    auto entries = makeMerkleEntries(3);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    std::string batchRoot = P::BatchRoot(entries);
    CHECK_FALSE(P::IsLegacyBatch(tree.root, batchRoot));
}

// test_merkle_invalid_hex_rejected: invalid event_hash hex must return ok=false.
// Ensures no fallback to raw string bytes / ASCII concatenation.
void test_merkle_invalid_hex_rejected() {
    namespace P = aegisdrive::protocol;
    const std::vector<std::string> bad_hashes = {
        "",                                   // empty
        "abc",                                // too short
        std::string(65, 'a'),                 // too long
        "gggg" + std::string(60, '0'),        // non-hex char
        "AAAA" + std::string(60, '0'),        // uppercase not allowed
        "abc1",                               // odd length
    };
    for (const auto& h : bad_hashes) {
        std::vector<P::EventHashEntry> entries = {{1, h}};
        P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
        CHECK_FALSE(tree.ok);
        P::MerkleProofResult pr = P::GenerateMerkleProof(entries, 0);
        CHECK_FALSE(pr.ok);
        P::VerifyBatchResult vb = P::VerifyBatch(entries, "abc");
        CHECK_FALSE(vb.ok);
    }
}

// test_merkle_verify_invalid_hex_returns_false: invalid hex inputs to
// VerifyMerkleProof must return false (not crash, not fallback).
void test_merkle_verify_invalid_hex_returns_false() {
    namespace P = aegisdrive::protocol;
    auto entries = makeMerkleEntries(2);
    P::MerkleTreeResult tree = P::BuildMerkleTree(entries);
    CHECK_TRUE(tree.ok);
    P::MerkleProofResult pr = P::GenerateMerkleProof(entries, 0);
    CHECK_TRUE(pr.ok);
    // Invalid leaf hash
    CHECK_FALSE(P::VerifyMerkleProof("invalid", pr.proof, tree.root));
    // Invalid root
    CHECK_FALSE(P::VerifyMerkleProof(tree.leaf_hashes[0], pr.proof, "invalid"));
    // Invalid sibling in proof
    std::vector<P::ProofNode> tampered = {{"invalid", false}};
    CHECK_FALSE(P::VerifyMerkleProof(tree.leaf_hashes[0], tampered, tree.root));
}

}  // namespace

int main() {
    test_canonical_json_key_order();
    test_canonical_json_nested();
    test_request_signing_base_parity();
    test_pop_signing_base_parity();
    test_body_hash_uses_canonical();
    test_fingerprint_from_aegis_string();
    test_fingerprint_shared_fixture();
    test_event_hash_determinism();
    test_batch_root_sorts_by_sequence();
    test_batch_root_empty();
    test_map_v2x_gateway_reason_code();
    test_map_ota_phase_legacy_alias();
    // Phase F4 — Merkle Tree parity tests.
    test_merkle_golden_vector_parity();
    test_merkle_single_leaf();
    test_merkle_two_leaves();
    test_merkle_three_leaves_odd();
    test_merkle_order_matters();
    test_merkle_proof_verify();
    test_merkle_proof_tamper_fails();
    test_merkle_leaf_tamper_fails();
    test_merkle_empty_error();
    test_merkle_root_differs_from_batch_root();
    test_is_legacy_batch();
    test_merkle_invalid_hex_rejected();
    test_merkle_verify_invalid_hex_returns_false();

    if (g_failures == 0) {
        std::cout << "protocol_contract: all tests PASS\n";
        return 0;
    }
    std::cout << "protocol_contract: " << g_failures << " FAILURES\n";
    return 1;
}
