#include "aegisdrive_gateway/offline_dk_verifier.hpp"

#include <algorithm>
#include <cctype>
#include <cstdio>

#include "aegisdrive_gateway/ecdsa_p256_verify.hpp"
#include "aegisdrive_gateway/hash_utils.hpp"

// offline_dk_verifier.cpp - C++ Gateway Offline Digital Key verifier (RM2-08C).
// Mirrors the frozen Go reference (reference_gateway.go / signature.go in
// apps/cloud-api-go/internal/application/digitalkeyoffline) byte-for-byte: same
// canonical signing digest, same low-S P-256 verify, same reason codes.

namespace aegisdrive {
namespace offline {

namespace {

// in-place lowercase ASCII (hex values are ASCII hex digits / 0x prefix).
std::string lower_hex(const std::string& in) {
    std::string s = in;
    std::transform(s.begin(), s.end(), s.begin(),
                   [](unsigned char c) { return static_cast<char>(std::tolower(c)); });
    return s;
}

std::string strip_0x(const std::string& in) {
    if (in.size() >= 2 && (in[0] == '0') && (in[1] == 'x' || in[1] == 'X'))
        return in.substr(2);
    return in;
}

bool iequals(const std::string& a, const std::string& b) {
    if (a.size() != b.size()) return false;
    for (std::size_t i = 0; i < a.size(); ++i) {
        if (std::tolower((unsigned char)a[i]) != std::tolower((unsigned char)b[i])) return false;
    }
    return true;
}

bool contains_action(const std::vector<std::string>& actions,
                     const std::string& action) {
    return std::find(actions.begin(), actions.end(), action) != actions.end();
}

// Append an RFC3339 UTC "YYYY-MM-DDTHH:MM:SSZ" for a unix timestamp (Howard
// Hinnant civil-from-days algorithm).
std::string rfc3339_utc(std::int64_t unix_secs) {
    std::int64_t days = unix_secs / 86400;
    std::int64_t rem = unix_secs % 86400;
    if (rem < 0) { rem += 86400; --days; }
    std::int64_t h = rem / 3600;
    std::int64_t m = (rem % 3600) / 60;
    std::int64_t s = rem % 60;
    // civil_from_days
    std::int64_t z = days + 719468;
    std::int64_t era = (z >= 0 ? z : z - 146096) / 146097;
    unsigned doe = static_cast<unsigned>(z - era * 146097);
    unsigned yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
    std::int64_t y = static_cast<std::int64_t>(yoe) + era * 400;
    unsigned doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    unsigned mp = (5 * doy + 2) / 153;
    unsigned d = doy - (153 * mp + 2) / 5 + 1;
    unsigned mo = mp + (mp < 10 ? 3 : -9);
    y += (mo <= 2);
    char buf[32];
    std::snprintf(buf, sizeof(buf), "%04lld-%02u-%02uT%02lld:%02lld:%02lldZ",
                  static_cast<long long>(y), mo, d,
                  static_cast<long long>(h), static_cast<long long>(m),
                  static_cast<long long>(s));
    return std::string(buf);
}

// JSON-escape a string value for the frozen signable object (protocol values are
// controlled ASCII identifiers; escaping is defensive).
std::string json_esc(const std::string& v) {
    std::string out;
    out.reserve(v.size());
    for (char c : v) {
        switch (c) {
            case '"': out += "\\\""; break;
            case '\\': out += "\\\\"; break;
            case '\n': out += "\\n"; break;
            case '\r': out += "\\r"; break;
            case '\t': out += "\\t"; break;
            default: out += c; break;
        }
    }
    return out;
}

}  // namespace

std::vector<unsigned char> request_signing_digest(const OfflineUseRequest& req) {
    // Frozen canonical JSON (field names and ordering MUST match the Go
    // reference requestSignableJSON). Numbers are bare (no quotes).
    std::string js = std::string("{\"protocol_version\":\"") + json_esc(req.protocol_version) +
        "\",\"request_id\":\"" + json_esc(req.request_id) +
        "\",\"lease_id\":\"" + json_esc(req.lease_id) +
        "\",\"sequence_no\":" + std::to_string(req.sequence_no) +
        ",\"counter\":" + std::to_string(req.counter) +
        ",\"device_id\":\"" + json_esc(req.device_id) +
        "\",\"vehicle_id\":\"" + json_esc(req.vehicle_id) +
        "\",\"gateway_id\":\"" + json_esc(req.gateway_id) +
        "\",\"action\":\"" + json_esc(req.action) +
        "\",\"nonce\":\"" + json_esc(req.nonce) +
        "\",\"authority_checkpoint_id\":\"" + json_esc(req.authority_checkpoint_id) +
        "\",\"payload_digest\":\"" + json_esc(req.payload_digest) +
        "\",\"requested_at\":\"" + rfc3339_utc(req.requested_at_unix) + "\"}";
    return sha256_bytes(js);
}

OfflineDkVerifier::OfflineDkVerifier(DeviceKeyResolver resolve) : resolve_key_(resolve) {}

bool verify_request_signature(const DevicePublicKey& key, const OfflineUseRequest& req) {
    if (!key.present || key.x.size() != 32 || key.y.size() != 32) return false;
    if (req.signature.empty()) return false;
    auto digest = request_signing_digest(req);
    return verify_low_s_ecdsa_p256(digest.data(), key.x.data(), key.y.data(), req.signature);
}

Verdict OfflineDkVerifier::verify_offline_use(const OfflineLease& lease,
                                              const OfflineUseRequest& req,
                                              const ConsumptionLedger& ledger,
                                              std::int64_t now_unix) const {
    Verdict fail;
    fail.allow = false;
    fail.lease_id = lease.lease_id;
    fail.verified_at_unix = now_unix;

    // 0. lease must be ACTIVE.
    if (lease.status != "ACTIVE") { fail.reason_code = kReasonLeaseStatus; return fail; }

    // 1. boundary - requester matches the lease binding triple.
    if (req.lease_id != lease.lease_id ||
        req.device_id != lease.device_id ||
        req.vehicle_id != lease.vehicle_id ||
        req.gateway_id != lease.gateway_id) {
        fail.reason_code = kReasonBindingMismatch; return fail;
    }

    // 2. request authenticity - signed by the device.
    if (resolve_key_ == nullptr) { fail.reason_code = kReasonKeyResolution; return fail; }
    DevicePublicKey dev = resolve_key_(req.device_id);
    if (!dev.present) { fail.reason_code = kReasonKeyResolution; return fail; }
    if (!verify_request_signature(dev, req)) { fail.reason_code = kReasonRequestSignature; return fail; }

    // 3. binding digest - recompute and compare (RM2-08A deterministic formula).
    //    The checkpoint hex is CANONICALLY lowercase (up90 stores BINARY(32);
    //    HEX() reads back uppercase; lowercasing keeps issue/verify consistent).
    std::string chk = lower_hex(strip_0x(lease.authority_checkpoint_id));
    std::string s = std::string("AEGIS-OFFLINE-DK-LEASE\n") + lease.device_id + "\n" +
                    lease.vehicle_id + "\n" + lease.gateway_id + "\n" + chk;
    auto recomputed = sha256_bytes(s);
    std::string rec_hex = sha256_hex(s);
    if (!iequals(lower_hex(rec_hex), lower_hex(strip_0x(lease.binding_digest)))) {
        fail.reason_code = kReasonBindingMismatch; return fail;
    }

    // 4. authority checkpoint - the request must target the leased checkpoint
    //    (re-verified locally; no cloud lookup).
    if (!iequals(strip_0x(req.authority_checkpoint_id),
                 strip_0x(lease.authority_checkpoint_id))) {
        fail.reason_code = kReasonCheckpointMismatch; return fail;
    }

    // 5. validity window.
    if (now_unix < lease.validity_start_unix || now_unix > lease.validity_end_unix) {
        fail.reason_code = kReasonOutsideValidity; return fail;
    }

    // 6. allowed action.
    if (!contains_action(lease.allowed_actions, req.action)) {
        fail.reason_code = kReasonActionNotAllowed; return fail;
    }

    // 7. use budget.
    if (lease.remaining_use_count <= 0) {
        fail.reason_code = kReasonBudgetExhausted; return fail;
    }

    // 8. slot / anti-replay (D2 64): counter must strictly exceed the highest
    //    consumed counter, and (lease, sequence) must not already be consumed.
    if (req.counter <= ledger.highest_consumed_counter) {
        fail.reason_code = kReasonCounterRollback; return fail;
    }
    for (const auto& item : ledger.consumed_sequences) {
        if (item.first == lease.lease_id && item.second == req.sequence_no) {
            fail.reason_code = kReasonSlotReplay; return fail;
        }
    }

    Verdict ok;
    ok.allow = true;
    ok.reason_code = kReasonOk;
    ok.lease_id = lease.lease_id;
    ok.verified_at_unix = now_unix;
    return ok;
}

void mark_consumed(ConsumptionLedger& ledger, const std::string& lease_id,
                   std::uint32_t seq, std::uint64_t counter) {
    for (auto& item : ledger.consumed_sequences) {
        if (item.first == lease_id && item.second == seq) return;  // idempotent
    }
    ledger.consumed_sequences.emplace_back(lease_id, seq);
    if (counter > ledger.highest_consumed_counter) {
        ledger.highest_consumed_counter = counter;
    }
}

}  // namespace offline
}  // namespace aegisdrive





