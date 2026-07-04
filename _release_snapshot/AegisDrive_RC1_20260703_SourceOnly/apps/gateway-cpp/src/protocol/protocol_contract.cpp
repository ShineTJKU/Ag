// AegisDrive Protocol Contract v1 — C++ implementation.
//
// See protocol_contract.hpp for the contract reference and
// docs/architecture/aegisdrive_protocol_contract_v1.md for the full spec.
#include "aegisdrive_gateway/protocol/protocol_contract.hpp"

#include <algorithm>
#include <sstream>

#include "aegisdrive_gateway/hash_utils.hpp"

namespace aegisdrive::protocol {

namespace {

// writeCanonical emits a canonical JSON serialization of `value` into `out`.
// Object keys are sorted by Unicode codepoint ascending (RFC 8785 JCS subset);
// arrays preserve order; no insignificant whitespace is emitted.
void writeCanonical(std::string& out, const nlohmann::json& value) {
    switch (value.type()) {
        case nlohmann::json::value_t::null:
            out += "null";
            break;
        case nlohmann::json::value_t::boolean:
            out += value.get<bool>() ? "true" : "false";
            break;
        case nlohmann::json::value_t::number_integer:
            out += std::to_string(value.get<std::int64_t>());
            break;
        case nlohmann::json::value_t::number_unsigned:
            out += std::to_string(value.get<std::uint64_t>());
            break;
        case nlohmann::json::value_t::number_float: {
            // nlohmann::json::dump() produces minimal float representation.
            out += value.dump();
            break;
        }
        case nlohmann::json::value_t::string: {
            // Use dump() for the string alone to get standard JSON escaping
            // including surrounding quotes.
            out += value.dump();
            break;
        }
        case nlohmann::json::value_t::array: {
            out += '[';
            bool first = true;
            for (const auto& item : value) {
                if (!first) out += ',';
                first = false;
                writeCanonical(out, item);
            }
            out += ']';
            break;
        }
        case nlohmann::json::value_t::object: {
            // Collect keys and sort by Unicode codepoint (byte-wise comparison
            // on UTF-8 is equivalent to codepoint comparison for canonical JSON).
            std::vector<std::string> keys;
            keys.reserve(value.size());
            for (auto it = value.begin(); it != value.end(); ++it) {
                keys.push_back(it.key());
            }
            std::sort(keys.begin(), keys.end());
            out += '{';
            bool first = true;
            for (const auto& key : keys) {
                if (!first) out += ',';
                first = false;
                // Emit the key as a JSON string (with quotes + escaping).
                out += nlohmann::json(key).dump();
                out += ':';
                writeCanonical(out, value[key]);
            }
            out += '}';
            break;
        }
        case nlohmann::json::value_t::binary:
            // Binary is not part of the protocol contract; fall back to dump().
            out += value.dump();
            break;
    }
}

}  // namespace

// ---------------------------------------------------------------------------
// §4 Canonical JSON
// ---------------------------------------------------------------------------

std::string CanonicalJSON(const nlohmann::json& value) {
    std::string out;
    out.reserve(256);
    writeCanonical(out, value);
    return out;
}

// ---------------------------------------------------------------------------
// §3 Fingerprint
// ---------------------------------------------------------------------------

std::string FingerprintFromAegisString(const std::string& aegis_public_key) {
    return ::aegisdrive::sha256_hex(aegis_public_key);
}

std::string FingerprintFromPEM(const std::string& pem) {
    // A PEM SPKI public key block looks like:
    //   -----BEGIN PUBLIC KEY-----
    //   <base64 DER lines>
    //   -----END PUBLIC KEY-----
    // We extract the DER bytes (between the headers) and SHA256 them.
    const std::string begin = "-----BEGIN PUBLIC KEY-----";
    const std::string end = "-----END PUBLIC KEY-----";
    auto b = pem.find(begin);
    if (b == std::string::npos) return "";
    auto e = pem.find(end, b);
    if (e == std::string::npos) return "";
    std::string body = pem.substr(b + begin.size(), e - (b + begin.size()));
    // Remove all whitespace / newlines from the base64 body.
    std::string b64;
    b64.reserve(body.size());
    for (char c : body) {
        if (c != '\n' && c != '\r' && c != ' ' && c != '\t') {
            b64 += c;
        }
    }
    // Decode base64 → DER bytes. We use a minimal inline decoder to avoid
    // pulling in OpenSSL just for this. The decoder handles standard base64.
    std::vector<unsigned char> der;
    der.reserve(b64.size() * 3 / 4);
    int val = 0, bits = 0;
    for (char c : b64) {
        if (c == '=') break;
        int v = -1;
        if (c >= 'A' && c <= 'Z') v = c - 'A';
        else if (c >= 'a' && c <= 'z') v = c - 'a' + 26;
        else if (c >= '0' && c <= '9') v = c - '0' + 52;
        else if (c == '+') v = 62;
        else if (c == '/') v = 63;
        else continue;  // skip unknown
        val = (val << 6) | v;
        bits += 6;
        if (bits >= 8) {
            bits -= 8;
            der.push_back((unsigned char)((val >> bits) & 0xFF));
        }
    }
    std::string der_str(der.begin(), der.end());
    return ::aegisdrive::sha256_hex(der_str);
}

// ---------------------------------------------------------------------------
// §5 Request signature
// ---------------------------------------------------------------------------

std::string RequestSigningBase(const std::string& method,
                               const std::string& path,
                               const std::string& body_hash,
                               const std::string& vehicle_id,
                               const std::string& gateway_id,
                               const std::string& identity_id,
                               const std::string& timestamp,
                               const std::string& nonce) {
    std::ostringstream oss;
    oss << method << '|' << path << '|' << body_hash << '|'
        << vehicle_id << '|' << gateway_id << '|' << identity_id << '|'
        << timestamp << '|' << nonce;
    return oss.str();
}

std::string ProofOfPossessionSigningBase(const std::string& vehicle_id,
                                         const std::string& gateway_id,
                                         const std::string& fingerprint,
                                         const std::string& pairing_token,
                                         const std::string& nonce) {
    std::ostringstream oss;
    oss << vehicle_id << '|' << gateway_id << '|' << fingerprint << '|'
        << pairing_token << '|' << nonce;
    return oss.str();
}

std::string BodyHash(const nlohmann::json& body) {
    std::string canonical = CanonicalJSON(body);
    return ::aegisdrive::sha256_hex(canonical);
}

std::string SHA256Hex(const std::string& data) {
    return ::aegisdrive::sha256_hex(data);
}

std::string SHA256Hex(const std::vector<unsigned char>& data) {
    std::string s(data.begin(), data.end());
    return ::aegisdrive::sha256_hex(s);
}

// ---------------------------------------------------------------------------
// §8 Evidence hash
// ---------------------------------------------------------------------------

std::string PayloadHash(const nlohmann::json& payload) {
    std::string canonical = CanonicalJSON(payload);
    return ::aegisdrive::sha256_hex(canonical);
}

std::string EventHash(const std::string& protocol_version,
                      const std::string& vehicle_id,
                      const std::string& gateway_id,
                      const std::string& event_type,
                      std::int64_t sequence_number,
                      const std::string& prev_event_hash,
                      const std::string& payload_hash) {
    std::ostringstream oss;
    oss << protocol_version << '|'
        << vehicle_id << '|'
        << gateway_id << '|'
        << event_type << '|'
        << sequence_number << '|'
        << prev_event_hash << '|'
        << payload_hash;
    return ::aegisdrive::sha256_hex(oss.str());
}

std::string BatchRoot(const std::vector<EventHashEntry>& entries) {
    if (entries.empty()) return "";
    std::vector<EventHashEntry> sorted = entries;
    std::sort(sorted.begin(), sorted.end(),
              [](const EventHashEntry& a, const EventHashEntry& b) {
                  return a.sequence_number < b.sequence_number;
              });
    std::string joined;
    joined.reserve(sorted.size() * 80);
    for (size_t i = 0; i < sorted.size(); ++i) {
        if (i > 0) joined += '|';
        joined += sorted[i].event_hash;
    }
    return ::aegisdrive::sha256_hex(joined);
}

// ---------------------------------------------------------------------------
// §9.5 V2X reason_code mapping
// ---------------------------------------------------------------------------

std::string MapV2XGatewayReasonCode(const std::string& gateway_code) {
    if (gateway_code == "REPLAY_DETECTED") return kV2XReasonReplayAttackDetected;
    if (gateway_code == "SENDER_REVOKED") return kV2XReasonSubjectRevoked;
    if (gateway_code == "SENDER_UNTRUSTED") return kV2XReasonTrustScoreTooLow;
    // Already-canonical or vehicle-side-only codes pass through unchanged.
    return gateway_code;
}

// ---------------------------------------------------------------------------
// §7.2 OTA phase legacy alias mapping
// ---------------------------------------------------------------------------

std::string MapOTAPhaseLegacyAlias(const std::string& phase) {
    if (phase == kOTAPhaseLegacyManifestFetch) return kOTAPhaseManifestFetched;
    if (phase == kOTAPhaseLegacyChunkDownload) return kOTAPhaseChunkDownloading;
    if (phase == kOTAPhaseLegacyPackageReassembly) return kOTAPhasePackageReassembled;
    if (phase == kOTAPhaseLegacyKeyGrant) return kOTAPhaseKeyGranted;
    if (phase == kOTAPhaseLegacyDecrypt) return kOTAPhaseDecrypted;
    // Already canonical or unknown — return unchanged.
    return phase;
}

}  // namespace aegisdrive::protocol
