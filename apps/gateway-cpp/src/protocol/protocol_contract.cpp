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
// §8.2 Merkle Tree (true standard Merkle Tree — distinct from legacy BatchRoot)
// ---------------------------------------------------------------------------

namespace {

// validate_event_hash_hex checks that s is a valid 64-char lowercase hex string
// (32-byte SHA256 output). Returns true if valid, false otherwise.
// This enforces the strict-no-fallback rule: event_hash must be real hex bytes,
// never raw ASCII string bytes.
bool validate_event_hash_hex(const std::string& s) {
    if (s.size() != 64) return false;
    for (size_t i = 0; i < s.size(); i++) {
        char c = s[i];
        if (!((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f'))) {
            return false;
        }
    }
    return true;
}

// hex_decode_strict decodes a hex string to bytes. On invalid hex, returns an
// empty vector — NO fallback to raw string bytes. This enforces the protocol
// hard constraint that event_hash must be real hex-decoded bytes.
std::vector<unsigned char> hex_decode_strict(const std::string& hex) {
    if (hex.size() % 2 != 0) {
        return {};  // strict: no fallback
    }
    std::vector<unsigned char> out;
    out.reserve(hex.size() / 2);
    auto nibble = [](char c) -> int {
        if (c >= '0' && c <= '9') return c - '0';
        if (c >= 'a' && c <= 'f') return c - 'a' + 10;
        if (c >= 'A' && c <= 'F') return c - 'A' + 10;
        return -1;
    };
    for (size_t i = 0; i < hex.size(); i += 2) {
        int hi = nibble(hex[i]);
        int lo = nibble(hex[i + 1]);
        if (hi < 0 || lo < 0) {
            return {};  // strict: no fallback to raw string bytes
        }
        out.push_back(static_cast<unsigned char>((hi << 4) | lo));
    }
    return out;
}

}  // namespace

std::string MerkleLeafHash(const std::string& event_hash_hex) {
    std::vector<unsigned char> leaf_bytes = hex_decode_strict(event_hash_hex);
    if (leaf_bytes.empty()) {
        return "";  // strict: no fallback to raw string bytes
    }
    std::string buf;
    buf.reserve(1 + leaf_bytes.size());
    buf.push_back(static_cast<char>(0x00));
    buf.append(reinterpret_cast<const char*>(leaf_bytes.data()), leaf_bytes.size());
    return ::aegisdrive::sha256_hex(buf);
}

std::string MerkleParentHash(const std::string& left_hex, const std::string& right_hex) {
    std::vector<unsigned char> left_bytes = hex_decode_strict(left_hex);
    std::vector<unsigned char> right_bytes = hex_decode_strict(right_hex);
    if (left_bytes.empty() || right_bytes.empty()) {
        return "";  // strict: no fallback to raw string bytes
    }
    std::string buf;
    buf.reserve(1 + left_bytes.size() + right_bytes.size());
    buf.push_back(static_cast<char>(0x01));
    buf.append(reinterpret_cast<const char*>(left_bytes.data()), left_bytes.size());
    buf.append(reinterpret_cast<const char*>(right_bytes.data()), right_bytes.size());
    return ::aegisdrive::sha256_hex(buf);
}

MerkleTreeResult BuildMerkleTree(const std::vector<EventHashEntry>& entries) {
    MerkleTreeResult result;
    if (entries.empty()) {
        result.ok = false;
        return result;
    }
    // 强制验证所有 event_hash 是合法 64 字符 hex——不允许 fallback 到 raw bytes。
    for (size_t i = 0; i < entries.size(); i++) {
        if (!validate_event_hash_hex(entries[i].event_hash)) {
            result.ok = false;
            return result;
        }
    }
    std::vector<EventHashEntry> sorted = entries;
    std::sort(sorted.begin(), sorted.end(),
              [](const EventHashEntry& a, const EventHashEntry& b) {
                  return a.sequence_number < b.sequence_number;
              });

    result.leaf_hashes.reserve(sorted.size());
    for (const auto& e : sorted) {
        result.leaf_hashes.push_back(MerkleLeafHash(e.event_hash));
    }

    std::vector<std::string> current = result.leaf_hashes;
    result.levels.push_back(current);
    while (current.size() > 1) {
        std::vector<std::string> next;
        next.reserve((current.size() + 1) / 2);
        for (size_t i = 0; i < current.size(); i += 2) {
            const std::string& left = current[i];
            std::string right = (i + 1 < current.size()) ? current[i + 1] : current[i];
            next.push_back(MerkleParentHash(left, right));
        }
        result.levels.push_back(next);
        current = next;
    }
    result.root = current[0];
    result.ok = true;
    return result;
}

MerkleProofResult GenerateMerkleProof(const std::vector<EventHashEntry>& entries,
                                      int leaf_index) {
    MerkleProofResult result;
    if (entries.empty()) {
        result.ok = false;
        return result;
    }
    if (leaf_index < 0 || leaf_index >= static_cast<int>(entries.size())) {
        result.ok = false;
        return result;
    }
    MerkleTreeResult tree = BuildMerkleTree(entries);
    if (!tree.ok) {
        result.ok = false;
        return result;
    }
    result.proof.reserve(tree.levels.size() - 1);
    int idx = leaf_index;
    for (size_t level = 0; level + 1 < tree.levels.size(); ++level) {
        const auto& nodes = tree.levels[level];
        int sibling_idx;
        bool is_left;
        if (idx % 2 == 0) {
            sibling_idx = idx + 1;
            if (sibling_idx >= static_cast<int>(nodes.size())) {
                sibling_idx = idx;  // duplicate-last: sibling is self
            }
            is_left = false;  // sibling on right
        } else {
            sibling_idx = idx - 1;
            is_left = true;  // sibling on left
        }
        ProofNode node;
        node.sibling_hash = nodes[sibling_idx];
        node.is_left = is_left;
        result.proof.push_back(node);
        idx /= 2;
    }
    result.ok = true;
    return result;
}

bool VerifyMerkleProof(const std::string& leaf_hash_hex,
                       const std::vector<ProofNode>& proof,
                       const std::string& root_hex) {
    // 严格验证所有输入是合法 64 字符 hex——不 fallback 到 raw bytes。
    if (!validate_event_hash_hex(leaf_hash_hex)) return false;
    if (!validate_event_hash_hex(root_hex)) return false;
    for (const auto& node : proof) {
        if (!validate_event_hash_hex(node.sibling_hash)) return false;
    }
    std::string current = leaf_hash_hex;
    for (const auto& node : proof) {
        if (node.is_left) {
            current = MerkleParentHash(node.sibling_hash, current);
        } else {
            current = MerkleParentHash(current, node.sibling_hash);
        }
    }
    return current == root_hex;
}

VerifyBatchResult VerifyBatch(const std::vector<EventHashEntry>& entries,
                              const std::string& expected_root_hex) {
    VerifyBatchResult result;
    MerkleTreeResult tree = BuildMerkleTree(entries);
    if (!tree.ok) {
        result.ok = false;
        return result;
    }
    result.recomputed_root = tree.root;
    result.ok = (tree.root == expected_root_hex);
    return result;
}

bool IsLegacyBatch(const std::string& merkle_root, const std::string& batch_root) {
    return merkle_root.empty() || merkle_root == batch_root;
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
