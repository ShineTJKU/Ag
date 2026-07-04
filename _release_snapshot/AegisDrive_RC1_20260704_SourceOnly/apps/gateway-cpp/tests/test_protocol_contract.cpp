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

    if (g_failures == 0) {
        std::cout << "protocol_contract: all tests PASS\n";
        return 0;
    }
    std::cout << "protocol_contract: " << g_failures << " FAILURES\n";
    return 1;
}
