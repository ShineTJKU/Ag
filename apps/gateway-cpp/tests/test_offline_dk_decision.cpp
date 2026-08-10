#include "aegisdrive_gateway/offline_dk_verifier.hpp"

#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

// test_offline_dk_decision.cpp - RM2-08C: the frozen 8-step offline decision.
// Every case mirrors a Go reference test (reference_gateway_test.go) and asserts
// the exact frozen reason code - cross-language conformance of the C++ verifier.
//
// Requests are signed deterministically with a fixed device key (d = kVector...)
// and fixed nonce k, with the signatures FROZEN as constants computed by an
// independent Python ECDSA implementation (not the C++ verifier code path). The
// signatures are recomputable from the canonical digest via request_signing_digest.

namespace {

void expect(bool cond, const std::string& msg) {
    if (!cond) throw std::runtime_error("ASSERT FAIL: " + msg);
}

std::vector<unsigned char> unhex(const std::string& s) {
    auto nib = [](char c) {
        if (c >= '0' && c <= '9') return (unsigned char)(c - '0');
        if (c >= 'a' && c <= 'f') return (unsigned char)(c - 'a' + 10);
        if (c >= 'A' && c <= 'F') return (unsigned char)(c - 'A' + 10);
        return (unsigned char)0;
    };
    std::vector<unsigned char> out;
    for (std::size_t i = 0; i + 1 < s.size(); i += 2)
        out.push_back((unsigned char)((nib(s[i]) << 4) | nib(s[i + 1])));
    return out;
}

const std::string kDevPubX = "60fed4ba255a9d31c961eb74c6356d68c049b8923b61fa6ce669622e60f29fb6";
const std::string kDevPubY = "7903fe1008b8bc99a41ae9e95628bc64f2f1b20c2d7e9f5177a3c294d4462299";

// checkpoints / payloads (frozen in the reference fixture)
const std::string kCp = "0xabababababababababababababababababababababababababababababababab";
const std::string kPd = "0xcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd";

// device public key resolver for the fixed device
aegisdrive::offline::DevicePublicKey resolve_device(const std::string& device_id) {
    aegisdrive::offline::DevicePublicKey k;
    if (device_id == "DEV-1" || device_id == "DEV-VECTOR") {
        k.x = unhex(kDevPubX);
        k.y = unhex(kDevPubY);
        k.present = true;
    }
    return k;
}
aegisdrive::offline::DevicePublicKey resolve_none(const std::string&) {
    return aegisdrive::offline::DevicePublicKey{};
}

// FROZEN signatures (computed by independent Python ECDSA, fixed nonce k)
const std::string kSigBase   = "3045022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd9202203e16cc2041a838709a0adaaf4c8a11818ba541344886ac04011747b024674ba0";
const std::string kSigTrunk  = "3045022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd920220691a4cd8c4ad2fe6464e2feb08a6cdc509f43b77dcc687f0b64daa6f4c620b2a";
const std::string kSigChkpt  = "3045022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd9202200ea6ee544b7bb6d5a7272de91553a331343bc74ec04079ed8a07c30d291c4506";
const std::string kSigCnt3   = "3045022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd92022007252c0766d1ee0cc42b1fbb955eab1bfb67373bf5c92379c8d7de7a0a3e7434";
const std::string kSigCnt4   = "3045022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd92022072a9fa026da121635766629d388217aa29a5928248d8a06ed48633419117e756";
const std::string kSigVehOth = "3045022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd9202200be723d998282e4abc5e6795813cc300aeee40dec21ff2cebd61a69c377ed657";

const std::int64_t kNow = 1786363200;          // 2026-08-10 12:00:00Z
const std::int64_t kDay = 3600;                // +-1h validity window in the Go fixture

aegisdrive::offline::OfflineLease make_lease() {
    aegisdrive::offline::OfflineLease l;
    l.lease_id = "L-08B-1";
    l.device_id = "DEV-1";
    l.vehicle_id = "VEH-1";
    l.gateway_id = "GW-1";
    l.authority_checkpoint_id = kCp;
    // binding digest = sha256("AEGIS-OFFLINE-DK-LEASE\nDEV-1\nVEH-1\nGW-1\n<lowercase cp hex>")
    l.binding_digest = "0x303f787f54d2a0c94b9e5d6180db797e56a9623fb91c172e0a7078b70d77d1e5";
    l.allowed_actions = {"UNLOCK", "LOCK"};
    l.validity_start_unix = kNow - kDay;
    l.validity_end_unix = kNow + kDay;
    l.remaining_use_count = 3;
    l.max_use_count = 3;
    l.capability_epoch_at_issue = 42;
    l.trust_epoch_at_issue = 7;
    l.status = "ACTIVE";
    return l;
}

aegisdrive::offline::OfflineUseRequest make_req(const std::string& sig_hex) {
    aegisdrive::offline::OfflineUseRequest r;
    r.protocol_version = "v1";
    r.request_id = "REQ-1";
    r.lease_id = "L-08B-1";
    r.sequence_no = 1;
    r.counter = 1;
    r.device_id = "DEV-1";
    r.vehicle_id = "VEH-1";
    r.gateway_id = "GW-1";
    r.action = "UNLOCK";
    r.nonce = "a-nonce";
    r.authority_checkpoint_id = kCp;
    r.payload_digest = kPd;
    r.requested_at_unix = kNow;
    r.signature = unhex(sig_hex);
    return r;
}

void expect_reason(aegisdrive::offline::OfflineDkVerifier& ver,
                   const aegisdrive::offline::OfflineLease& lease,
                   const aegisdrive::offline::OfflineUseRequest& req,
                   const aegisdrive::offline::ConsumptionLedger& ledger,
                   bool want_allow, const std::string& want_code,
                   const std::string& label) {
    auto v = ver.verify_offline_use(lease, req, ledger, kNow);
    expect(v.allow == want_allow,
           label + ": allow mismatch (got " + (v.allow ? "true" : "false") + ")");
    expect(v.reason_code == want_code,
           label + ": reason mismatch (got " + v.reason_code + " want " + want_code + ")");
}

}  // namespace

int main() {
    try {
        auto lease = make_lease();

        // Happy path -> ALLOW
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigBase);
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, lease, req, ledger, true,
                          aegisdrive::offline::kReasonOk, "happy path");
        }

        // Lease not ACTIVE -> LEASE_NOT_ACTIVE
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigBase);
            auto l = lease; l.status = "REVOKED";
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, l, req, ledger, false,
                          aegisdrive::offline::kReasonLeaseStatus, "lease not active");
        }

        // Binding triple mismatch (vehicle) -> BINDING_MISMATCH
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigBase); req.vehicle_id = "VEH-OTHER";
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, lease, req, ledger, false,
                          aegisdrive::offline::kReasonBindingMismatch, "binding vehicle");
        }

        // Device key unresolved -> DEVICE_KEY_UNRESOLVED
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_none);
            auto req = make_req(kSigBase);
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, lease, req, ledger, false,
                          aegisdrive::offline::kReasonKeyResolution, "key unresolved");
        }

        // Tampered signature -> REQ_SIGNATURE_INVALID
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            // sign over TRUNK, then set action back to UNLOCK -> stale signature
            auto req = make_req(kSigTrunk); req.action = "UNLOCK";
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, lease, req, ledger, false,
                          aegisdrive::offline::kReasonRequestSignature, "tampered sig");
        }

        // Binding digest mismatch -> BINDING_MISMATCH
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigBase);
            auto l = lease; l.binding_digest = "0x" + std::string(64, '1');
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, l, req, ledger, false,
                          aegisdrive::offline::kReasonBindingMismatch, "binding digest");
        }

        // Checkpoint mismatch (request targets different checkpoint) -> CHECKPOINT_MISMATCH
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigChkpt);
            req.authority_checkpoint_id = "0x" + std::string(64, 'f');
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, lease, req, ledger, false,
                          aegisdrive::offline::kReasonCheckpointMismatch, "checkpoint mismatch");
        }

        // Outside validity -> OUTSIDE_VALIDITY
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigBase);
            aegisdrive::offline::ConsumptionLedger ledger;
            auto v = ver.verify_offline_use(lease, req, ledger, kNow + 2 * kDay);
            expect(v.reason_code == aegisdrive::offline::kReasonOutsideValidity,
                   "outside validity reason");
        }

        // Action not allowed -> ACTION_NOT_ALLOWED
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigTrunk); req.action = "TRUNK";
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, lease, req, ledger, false,
                          aegisdrive::offline::kReasonActionNotAllowed, "action not allowed");
        }

        // Budget exhausted -> USE_BUDGET_EXHAUSTED
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigBase);
            auto l = lease; l.remaining_use_count = 0;
            aegisdrive::offline::ConsumptionLedger ledger;
            expect_reason(ver, l, req, ledger, false,
                          aegisdrive::offline::kReasonBudgetExhausted, "budget exhausted");
        }

        // Counter rollback (lower) -> COUNTER_ROLLBACK_DENIED
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigCnt3); req.counter = 3;
            aegisdrive::offline::ConsumptionLedger ledger;
            ledger.highest_consumed_counter = 5;
            expect_reason(ver, lease, req, ledger, false,
                          aegisdrive::offline::kReasonCounterRollback, "counter rollback");
        }

        // Equal counter replay -> COUNTER_ROLLBACK_DENIED
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigCnt4); req.counter = 4;
            aegisdrive::offline::ConsumptionLedger ledger;
            ledger.highest_consumed_counter = 4;
            expect_reason(ver, lease, req, ledger, false,
                          aegisdrive::offline::kReasonCounterRollback, "equal counter replay");
        }

        // Slot double-consume -> SLOT_REPLAY_DENIED
        {
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto req = make_req(kSigBase);  // seq=1
            aegisdrive::offline::ConsumptionLedger ledger;
            ledger.consumed_sequences.emplace_back(lease.lease_id, req.sequence_no);
            ledger.highest_consumed_counter = 0;  // counter must still pass the > check
            expect_reason(ver, lease, req, ledger, false,
                          aegisdrive::offline::kReasonSlotReplay, "slot double consume");
        }

        // mark_consumed idempotency + counter advance
        {
            aegisdrive::offline::ConsumptionLedger ledger;
            aegisdrive::offline::mark_consumed(ledger, "L-08B-1", 1, 1);
            expect(ledger.highest_consumed_counter == 1, "mark highest counter");
            expect(ledger.consumed_sequences.size() == 1, "mark seq count");
            aegisdrive::offline::mark_consumed(ledger, "L-08B-1", 1, 100);  // idempotent, no dup
            expect(ledger.consumed_sequences.size() == 1, "mark idempotent");
            expect(ledger.highest_consumed_counter == 1, "mark idempotent highest");
        }

        std::cout << "PASS test_offline_dk_decision\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_offline_dk_decision: " << exc.what() << "\n";
        return 1;
    }
}

