#include "aegisdrive_gateway/gateway_identity_manager.hpp"

#include <chrono>
#include <cstdlib>
#include <filesystem>
#include <fstream>
#include <sstream>
#include <ctime>
#include <vector>

#include "../third_party/httplib.h"
#ifdef _WIN32
#include <windows.h>
#include <bcrypt.h>
#pragma comment(lib, "bcrypt.lib")
#endif
#include "aegisdrive_gateway/hash_utils.hpp"
#include "aegisdrive_gateway/protocol/protocol_contract.hpp"
#ifndef _WIN32
#include "aegisdrive_gateway/linux_crypto.hpp"
#endif

namespace fs = std::filesystem;

namespace aegisdrive {
namespace {

std::string env_or(const char* key, const std::string& fallback) {
    const char* value = std::getenv(key);
    return value && *value ? value : fallback;
}

// GatewaySignatureConstants holds the header names and algorithm identifier
// shared between the C++ gateway and the Go cloud middleware.
struct GatewaySignatureConstants {
    static constexpr const char* kAlgorithm = "ECDSA-P256-SHA256";
    static constexpr const char* kHeaderVehicleID = "X-Aegis-Vehicle-Id";
    static constexpr const char* kHeaderGatewayID = "X-Aegis-Gateway-Id";
    static constexpr const char* kHeaderIdentityID = "X-Aegis-Identity-Id";
    static constexpr const char* kHeaderTimestamp = "X-Aegis-Timestamp";
    static constexpr const char* kHeaderNonce = "X-Aegis-Nonce";
    static constexpr const char* kHeaderSignature = "X-Aegis-Signature";
    static constexpr const char* kHeaderAlgorithm = "X-Aegis-Signature-Algorithm";
};

std::string now_iso_profile() {
    using clock = std::chrono::system_clock;
    return std::to_string(clock::to_time_t(clock::now()));
}

long long now_epoch_profile() {
    using clock = std::chrono::system_clock;
    return static_cast<long long>(clock::to_time_t(clock::now()));
}

long long profile_ttl_seconds() {
    const auto raw = env_or("AEGIS_GATEWAY_PROFILE_TTL_SECONDS", "300");
    try {
        return std::stoll(raw);
    } catch (...) {
        return 300;
    }
}

std::string read_file(const fs::path& path) {
    std::ifstream stream(path, std::ios::binary);
    if (!stream) return {};
    std::ostringstream buffer;
    buffer << stream.rdbuf();
    return buffer.str();
}

static const std::string base64_chars_profile =
    "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    "abcdefghijklmnopqrstuvwxyz"
    "0123456789+/";

std::string base64_encode_profile(const std::vector<unsigned char>& bytes) {
    std::string out;
    int val = 0;
    int valb = -6;
    for (unsigned char c : bytes) {
        val = (val << 8) + c;
        valb += 8;
        while (valb >= 0) {
            out.push_back(base64_chars_profile[(val >> valb) & 0x3F]);
            valb -= 6;
        }
    }
    if (valb > -6) out.push_back(base64_chars_profile[((val << 8) >> (valb + 8)) & 0x3F]);
    while (out.size() % 4) out.push_back('=');
    return out;
}

std::vector<unsigned char> base64_decode_profile(const std::string& encoded) {
    std::vector<unsigned char> result;
    std::vector<int> table(256, -1);
    for (int i = 0; i < 64; ++i) table[static_cast<unsigned char>(base64_chars_profile[i])] = i;
    int val = 0;
    int valb = -8;
    for (unsigned char c : encoded) {
        if (table[c] == -1) break;
        val = (val << 6) + table[c];
        valb += 6;
        if (valb >= 0) {
            result.push_back(static_cast<unsigned char>((val >> valb) & 0xFF));
            valb -= 8;
        }
    }
    return result;
}

// hex_encode_bytes returns a lowercase hex string for the given byte vector.
std::string hex_encode_bytes(const std::vector<unsigned char>& bytes) {
    static const char hex_chars[] = "0123456789abcdef";
    std::string out;
    out.reserve(bytes.size() * 2);
    for (const auto byte : bytes) {
        out.push_back(hex_chars[(byte >> 4) & 0x0F]);
        out.push_back(hex_chars[byte & 0x0F]);
    }
    return out;
}

std::string public_key_from_private_key_file(const fs::path& path) {
    const std::string raw = read_file(path);
    if (raw.empty()) return {};
    try {
        const auto json = nlohmann::json::parse(raw);
        return json.value("public_key", "");
    } catch (...) {
        return {};
    }
}

#ifdef _WIN32
std::string generate_gateway_keypair_json() {
    BCRYPT_ALG_HANDLE alg = nullptr;
    BCRYPT_KEY_HANDLE key = nullptr;
    NTSTATUS status = BCryptOpenAlgorithmProvider(&alg, BCRYPT_ECDH_P256_ALGORITHM, nullptr, 0);
    if (!BCRYPT_SUCCESS(status)) return {};
    status = BCryptGenerateKeyPair(alg, &key, 256, 0);
    if (BCRYPT_SUCCESS(status)) {
        status = BCryptFinalizeKeyPair(key, 0);
    }
    if (!BCRYPT_SUCCESS(status)) {
        if (key) BCryptDestroyKey(key);
        BCryptCloseAlgorithmProvider(alg, 0);
        return {};
    }

    ULONG blob_size = 0;
    status = BCryptExportKey(key, nullptr, BCRYPT_ECCPRIVATE_BLOB, nullptr, 0, &blob_size, 0);
    std::vector<unsigned char> blob(blob_size);
    if (BCRYPT_SUCCESS(status)) {
        status = BCryptExportKey(key, nullptr, BCRYPT_ECCPRIVATE_BLOB, blob.data(), blob_size, &blob_size, 0);
    }
    BCryptDestroyKey(key);
    BCryptCloseAlgorithmProvider(alg, 0);
    if (!BCRYPT_SUCCESS(status) || blob_size < sizeof(BCRYPT_ECCKEY_BLOB)) return {};

    auto* header = reinterpret_cast<BCRYPT_ECCKEY_BLOB*>(blob.data());
    const ULONG cb = header->cbKey;
    const std::size_t offset = sizeof(BCRYPT_ECCKEY_BLOB);
    if (blob.size() < offset + static_cast<std::size_t>(cb) * 3) return {};
    std::vector<unsigned char> x(blob.begin() + offset, blob.begin() + offset + cb);
    std::vector<unsigned char> y(blob.begin() + offset + cb, blob.begin() + offset + cb * 2);
    std::vector<unsigned char> d(blob.begin() + offset + cb * 2, blob.begin() + offset + cb * 3);
    std::vector<unsigned char> public_sec1;
    public_sec1.reserve(65);
    public_sec1.push_back(0x04);
    public_sec1.insert(public_sec1.end(), x.begin(), x.end());
    public_sec1.insert(public_sec1.end(), y.begin(), y.end());
    const std::string public_key = "AEGIS-ECDH-P256:" + base64_encode_profile(public_sec1);

    nlohmann::json key_json = {
        {"kty", "EC"},
        {"crv", "P-256"},
        {"alg", "ECDH_P256"},
        {"x_b64", base64_encode_profile(x)},
        {"y_b64", base64_encode_profile(y)},
        {"d_b64", base64_encode_profile(d)},
        {"public_key", public_key},
    };
    return key_json.dump(2);
}
#endif

#ifdef _WIN32
// sign_ecdsa_p256_sha256 imports the gateway's P-256 private key (read from
// the JSON key file produced by generate_gateway_keypair_json) into a Windows
// BCrypt ECDSA-P256 key handle and signs the SHA-256 digest of signing_base.
// The returned signature is the ASN.1 DER-encoded (r, s) pair, hex-encoded.
// Returns an empty string on any failure.
std::string sign_ecdsa_p256_sha256(const nlohmann::json& key_json, const std::string& signing_base) {
    if (!key_json.contains("d_b64") || !key_json.contains("x_b64") || !key_json.contains("y_b64")) {
        return {};
    }
    const auto d_bytes = base64_decode_profile(key_json.value("d_b64", ""));
    const auto x_bytes = base64_decode_profile(key_json.value("x_b64", ""));
    const auto y_bytes = base64_decode_profile(key_json.value("y_b64", ""));
    if (d_bytes.size() != 32 || x_bytes.size() != 32 || y_bytes.size() != 32) {
        return {};
    }

    // Build a BCRYPT_ECDSA_PRIVATE_P256_BLOB: header + X(32) + Y(32) + D(32).
    constexpr ULONG kKeyBytes = 32;
    std::vector<unsigned char> blob(sizeof(BCRYPT_ECCKEY_BLOB) + kKeyBytes * 3, 0);
    auto* header = reinterpret_cast<BCRYPT_ECCKEY_BLOB*>(blob.data());
    header->dwMagic = BCRYPT_ECDSA_PRIVATE_P256_MAGIC;
    header->cbKey = kKeyBytes;
    std::copy(x_bytes.begin(), x_bytes.end(), blob.begin() + sizeof(BCRYPT_ECCKEY_BLOB));
    std::copy(y_bytes.begin(), y_bytes.end(), blob.begin() + sizeof(BCRYPT_ECCKEY_BLOB) + kKeyBytes);
    std::copy(d_bytes.begin(), d_bytes.end(), blob.begin() + sizeof(BCRYPT_ECCKEY_BLOB) + kKeyBytes * 2);

    BCRYPT_ALG_HANDLE alg = nullptr;
    BCRYPT_KEY_HANDLE key = nullptr;
    NTSTATUS status = BCryptOpenAlgorithmProvider(&alg, BCRYPT_ECDSA_P256_ALGORITHM, nullptr, 0);
    if (!BCRYPT_SUCCESS(status)) return {};
    // ECC private keys are asymmetric and must be imported with
    // BCryptImportKeyPair (not BCryptImportKey, which returns
    // STATUS_NOT_SUPPORTED for ECC blobs).
    status = BCryptImportKeyPair(alg, nullptr, BCRYPT_ECCPRIVATE_BLOB, &key,
                                 blob.data(), static_cast<ULONG>(blob.size()), 0);
    if (!BCRYPT_SUCCESS(status)) {
        BCryptCloseAlgorithmProvider(alg, 0);
        return {};
    }

    // BCryptSignHash for ECDSA produces raw IEEE P1363 (r || s, 64 bytes for
    // P-256). The cloud API verifies with ecdsa.VerifyASN1 which expects ASN.1
    // DER, so convert the raw signature to DER before returning.
    std::vector<unsigned char> hash = sha256_bytes(signing_base);

    ULONG sig_size = 0;
    status = BCryptSignHash(key, nullptr, hash.data(), static_cast<ULONG>(hash.size()),
                            nullptr, 0, &sig_size, 0);
    if (!BCRYPT_SUCCESS(status)) {
        BCryptDestroyKey(key);
        BCryptCloseAlgorithmProvider(alg, 0);
        return {};
    }
    std::vector<unsigned char> raw_sig(sig_size);
    status = BCryptSignHash(key, nullptr, hash.data(), static_cast<ULONG>(hash.size()),
                            raw_sig.data(), sig_size, &sig_size, 0);
    BCryptDestroyKey(key);
    BCryptCloseAlgorithmProvider(alg, 0);
    if (!BCRYPT_SUCCESS(status)) return {};

    raw_sig.resize(sig_size);
    if (raw_sig.size() != 64) return {};

    auto encode_integer = [](const unsigned char* val) {
        std::vector<unsigned char> out;
        out.push_back(0x02);
        size_t i = 0;
        while (i < 31 && val[i] == 0) ++i;
        size_t vlen = 32 - i;
        if (val[i] & 0x80) {
            out.push_back(static_cast<unsigned char>(vlen + 1));
            out.push_back(0x00);
        } else {
            out.push_back(static_cast<unsigned char>(vlen));
        }
        out.insert(out.end(), val + i, val + 32);
        return out;
    };
    auto r_der = encode_integer(raw_sig.data());
    auto s_der = encode_integer(raw_sig.data() + 32);
    std::vector<unsigned char> der;
    der.push_back(0x30);
    der.push_back(static_cast<unsigned char>(r_der.size() + s_der.size()));
    der.insert(der.end(), r_der.begin(), r_der.end());
    der.insert(der.end(), s_der.begin(), s_der.end());
    return hex_encode_bytes(der);
}

// generate_random_nonce returns a 32-character hex string (16 random bytes)
// suitable for use as the X-Aegis-Nonce header value.
std::string generate_random_nonce() {
    unsigned char buffer[16] = {0};
    NTSTATUS status = BCryptGenRandom(nullptr, buffer, sizeof(buffer), BCRYPT_USE_SYSTEM_PREFERRED_RNG);
    if (!BCRYPT_SUCCESS(status)) {
        // Fallback: use the current time. This is not cryptographically random
        // but is better than a constant.
        const auto now = std::chrono::system_clock::now().time_since_epoch().count();
        for (std::size_t i = 0; i < sizeof(buffer); ++i) {
            buffer[i] = static_cast<unsigned char>((now >> (i * 8)) & 0xFF);
        }
    }
    std::vector<unsigned char> bytes(buffer, buffer + sizeof(buffer));
    return hex_encode_bytes(bytes);
}
#else
// Linux: ECDSA-P256 signing via OpenSSL (see linux_crypto.cpp).
std::string sign_ecdsa_p256_sha256(const nlohmann::json& key_json, const std::string& signing_base) {
    return aegisdrive::linux_crypto::sign_ecdsa_p256_sha256(key_json.dump(), signing_base);
}
std::string generate_random_nonce() {
    return aegisdrive::linux_crypto::generate_random_nonce_hex();
}
#endif

// load_private_key_json reads and parses the gateway private key file.
// Returns an empty json object on failure.
nlohmann::json load_private_key_json(const std::string& path) {
    const std::string raw = read_file(path);
    if (raw.empty()) return {};
    try {
        return nlohmann::json::parse(raw);
    } catch (...) {
        return {};
    }
}

void write_file(const fs::path& path, const std::string& content) {
    fs::create_directories(path.parent_path());
    std::ofstream stream(path, std::ios::binary | std::ios::trunc);
    stream << content;
}

} // namespace

void GatewayIdentityManager::initialize() {
    profile_path_ = env_or("AEGIS_GATEWAY_PROFILE_PATH", (fs::path("runtime") / "gateway" / "identity" / "profile.json").string());
    profile_.cloud_base_url = env_or("AEGIS_CLOUD_BASE_URL", "http://cloud-api-go:8001");
    profile_.gateway_id = env_or("AEGIS_GATEWAY_ID", "GATEWAY_001");
    profile_.private_key_path = env_or("AEGIS_GATEWAY_PRIVATE_KEY_PATH", (fs::path("runtime") / "gateway" / "identity" / "gateway.key").string());

    if (load_profile()) {
        ensure_private_key();
        profile_.public_key = public_key_from_private_key_file(profile_.private_key_path);
        if (!profile_.public_key.empty()) {
            profile_.public_key_fingerprint = aegisdrive::protocol::FingerprintFromAegisString(profile_.public_key);
        }
        if (!env_or("AEGIS_GATEWAY_ENROLLMENT_TOKEN", "").empty()) {
            enroll_with_cloud();
        }
        if (!pull_profile()) {
            profile_.profile_sync_status = "PROFILE_STALE";
            profile_.cloud_verified_binding_status = "CLOUD_UNVERIFIED";
            if (profile_.last_profile_error.empty()) {
                profile_.last_profile_error = "CLOUD_PROFILE_UNAVAILABLE";
            }
        }
        save_profile();
        return;
    }
    ensure_private_key();
    profile_.public_key = public_key_from_private_key_file(profile_.private_key_path);
    profile_.public_key_fingerprint = aegisdrive::protocol::FingerprintFromAegisString(profile_.public_key);
    profile_.local_profile_loaded = true;
    if (!enroll_with_cloud()) {
        profile_.binding_status = "WAITING_GATEWAY";
        profile_.cloud_verified_binding_status = "CLOUD_UNVERIFIED";
        profile_.profile_sync_status = "CLOUD_PROFILE_UNAVAILABLE";
        profile_.last_profile_error = "CLOUD_PROFILE_UNAVAILABLE";
    }
    save_profile();
}

bool GatewayIdentityManager::load_profile() {
    const std::string raw = read_file(profile_path_);
    if (raw.empty()) return false;
    try {
        auto json = nlohmann::json::parse(raw);
        profile_.gateway_id = json.value("gateway_id", profile_.gateway_id);
        profile_.vehicle_id = json.value("vehicle_id", "");
        profile_.public_key_fingerprint = json.value("public_key_fingerprint", "");
        profile_.previous_public_key_fingerprint = json.value("previous_public_key_fingerprint", "");
        profile_.public_key = json.value("public_key", "");
        profile_.private_key_path = json.value("private_key_path", profile_.private_key_path);
        profile_.cloud_base_url = json.value("cloud_base_url", profile_.cloud_base_url);
        profile_.binding_status = json.value("binding_status", "WAITING_GATEWAY");
        profile_.cloud_verified_binding_status = json.value("cloud_verified_binding_status", "CLOUD_UNVERIFIED");
        profile_.profile_sync_status = json.value("profile_sync_status", "NOT_SYNCED");
        profile_.last_profile_sync_at = json.value("last_profile_sync_at", "");
        profile_.last_profile_error = json.value("last_profile_error", "");
        profile_.profile_fresh_until = json.value("profile_fresh_until", 0LL);
        profile_.local_profile_loaded = true;
        return true;
    } catch (...) {
        return false;
    }
}

void GatewayIdentityManager::save_profile() const {
    write_file(profile_path_, profile_json().dump(2));
}

void GatewayIdentityManager::ensure_private_key() {
    const std::string existing = read_file(profile_.private_key_path);
    if (!public_key_from_private_key_file(profile_.private_key_path).empty()) return;
    if (!existing.empty()) {
        profile_.previous_public_key_fingerprint = aegisdrive::protocol::FingerprintFromAegisString(existing);
    }
#ifdef _WIN32
    const std::string keypair = generate_gateway_keypair_json();
    if (!keypair.empty()) {
        write_file(profile_.private_key_path, keypair);
        return;
    }
#else
    // Linux: generate real P-256 keypair via OpenSSL.
    try {
        const std::string keypair = aegisdrive::linux_crypto::generate_p256_keypair_json();
        if (!keypair.empty()) {
            write_file(profile_.private_key_path, keypair);
            return;
        }
    } catch (const std::exception& exc) {
        // Fall through to FINGERPRINT_ONLY if OpenSSL fails.
    }
#endif
    const std::string seed = profile_.gateway_id + "|" + now_iso_profile() + "|local-private-key-material";
    write_file(profile_.private_key_path, nlohmann::json{
        {"kty", "LOCAL_ONLY"},
        {"alg", "FINGERPRINT_ONLY"},
        {"seed_sha256", sha256_hex(seed)},
        {"public_key", "FINGERPRINT_ONLY:" + sha256_hex(seed)},
    }.dump(2));
}

bool GatewayIdentityManager::enroll_with_cloud() {
    const std::string token = env_or("AEGIS_GATEWAY_ENROLLMENT_TOKEN", "");
    if (token.empty()) return false;

    httplib::Client client(profile_.cloud_base_url);
    client.set_read_timeout(5, 0);
    client.set_write_timeout(5, 0);
    client.set_connection_timeout(3, 0);

    // The vehicle_id is required to build the proof-of-possession signing
    // base. When the gateway already knows its vehicle_id (from a prior
    // profile load or env var) it can produce a valid signature; otherwise
    // the cloud will reject the proof and enrollment will fail closed.
    const std::string vehicle_id = env_or("AEGIS_GATEWAY_VEHICLE_ID", profile_.vehicle_id);
    if (!vehicle_id.empty()) {
        profile_.vehicle_id = vehicle_id;
    }

    nlohmann::json body = {
        {"enrollment_token", token},
        {"gateway_id", profile_.gateway_id},
        {"public_key_fingerprint", profile_.public_key_fingerprint},
        {"previous_public_key_fingerprint", profile_.previous_public_key_fingerprint},
        {"public_key", profile_.public_key},
        {"public_key_pem", profile_.public_key},
        {"software_version", env_or("AEGIS_GATEWAY_SOFTWARE_VERSION", "gateway-cpp-local")},
    };

    // Attach proof-of-possession when the gateway has a real P-256 key. The
    // cloud enrollment handler requires this whenever public_key is present;
    // gateways that fall back to FINGERPRINT_ONLY skip this step.
    if (!profile_.public_key.empty() && profile_.public_key.find("AEGIS-ECDH-P256:") == 0) {
        const std::string nonce = generate_random_nonce();
        const std::string signature = prove_possession(token, nonce);
        if (!signature.empty()) {
            body["nonce"] = nonce;
            body["proof_of_possession_signature"] = signature;
        } else {
            // Without a valid signature the cloud will reject the enrollment;
            // surface the reason so operators can investigate.
            profile_.last_profile_error = "PROOF_OF_POSSESSION_UNAVAILABLE";
        }
    }

    auto response = client.Post("/api/v1/gateways/enroll", body.dump(), "application/json");
    if (!response || response->status < 200 || response->status >= 300) {
        profile_.last_profile_error = "CLOUD_PROFILE_UNAVAILABLE";
        return false;
    }
    try {
        auto parsed = nlohmann::json::parse(response->body).value("data", nlohmann::json::object());
        profile_.vehicle_id = parsed.value("vehicle_id", "");
        profile_.binding_status = parsed.value("binding_status", "WAITING_GATEWAY");
        profile_.cloud_verified_binding_status = profile_.binding_status;
        profile_.profile_sync_status = "SYNCED";
        profile_.last_profile_error.clear();
        profile_.last_profile_sync_at = now_iso_profile();
        profile_.profile_fresh_until = now_epoch_profile() + profile_ttl_seconds();
        return true;
    } catch (...) {
        profile_.last_profile_error = "CLOUD_PROFILE_PARSE_FAILED";
        return false;
    }
}

bool GatewayIdentityManager::refresh_profile() {
    const bool ok = pull_profile();
    if (ok) {
        save_profile();
    }
    return ok;
}

bool GatewayIdentityManager::pull_profile() {
    if (profile_.gateway_id.empty() || profile_.cloud_base_url.empty()) return false;
    httplib::Client client(profile_.cloud_base_url);
    client.set_read_timeout(5, 0);
    client.set_write_timeout(5, 0);
    client.set_connection_timeout(3, 0);
    auto response = client.Get(("/api/v1/gateways/" + profile_.gateway_id + "/profile").c_str());
    if (!response || response->status < 200 || response->status >= 300) {
        profile_.last_profile_error = "CLOUD_PROFILE_UNAVAILABLE";
        return false;
    }
    try {
        auto data = nlohmann::json::parse(response->body).value("data", nlohmann::json::object());
        const auto cloud_gateway_id = data.value("gateway_id", profile_.gateway_id);
        const auto cloud_vehicle_id = data.value("vehicle_id", profile_.vehicle_id);
        const auto cloud_fingerprint = data.value("public_key_fingerprint", profile_.public_key_fingerprint);
        const auto cloud_public_key = data.value("public_key", profile_.public_key);
        const auto cloud_binding_status = data.value("binding_status", "WAITING_GATEWAY");
        if (cloud_gateway_id != profile_.gateway_id) {
            profile_.last_profile_error = "PROFILE_GATEWAY_MISMATCH";
            profile_.profile_sync_status = "PROFILE_STALE";
            profile_.cloud_verified_binding_status = cloud_binding_status;
            return false;
        }
        if (!profile_.vehicle_id.empty() && !cloud_vehicle_id.empty() && cloud_vehicle_id != profile_.vehicle_id) {
            profile_.last_profile_error = "PROFILE_VEHICLE_MISMATCH";
            profile_.profile_sync_status = "PROFILE_STALE";
            profile_.cloud_verified_binding_status = cloud_binding_status;
            return false;
        }
        if (!profile_.public_key_fingerprint.empty() && !cloud_fingerprint.empty() && cloud_fingerprint != profile_.public_key_fingerprint) {
            profile_.last_profile_error = "PROFILE_FINGERPRINT_MISMATCH";
            profile_.profile_sync_status = "PROFILE_STALE";
            profile_.cloud_verified_binding_status = cloud_binding_status;
            return false;
        }
        profile_.vehicle_id = cloud_vehicle_id;
        profile_.public_key = cloud_public_key;
        profile_.public_key_fingerprint = cloud_fingerprint;
        profile_.binding_status = cloud_binding_status;
        profile_.cloud_verified_binding_status = cloud_binding_status;
        profile_.profile_sync_status = "SYNCED";
        profile_.last_profile_error.clear();
        profile_.last_profile_sync_at = now_iso_profile();
        profile_.profile_fresh_until = now_epoch_profile() + profile_ttl_seconds();
        return true;
    } catch (...) {
        profile_.last_profile_error = "CLOUD_PROFILE_PARSE_FAILED";
        return false;
    }
}

bool GatewayIdentityManager::cloud_profile_verified() const {
	if (!profile_.local_profile_loaded) return false;
	if (profile_.profile_sync_status != "SYNCED") return false;
	if (profile_.profile_fresh_until <= now_epoch_profile()) return false;
	if (profile_.gateway_id.empty() || profile_.vehicle_id.empty() || profile_.public_key_fingerprint.empty()) return false;
	// REVOKED must never pass cloud verification, even if local binding_status matches
	if (profile_.cloud_verified_binding_status == "REVOKED") return false;
	return profile_.cloud_verified_binding_status == profile_.binding_status;
}

bool GatewayIdentityManager::binding_active() const {
    return cloud_profile_verified() && profile_.cloud_verified_binding_status == "ACTIVE";
}

std::string GatewayIdentityManager::binding_block_reason() const {
    if (!profile_.last_profile_error.empty()) return profile_.last_profile_error;
    if (profile_.profile_sync_status == "PROFILE_STALE") return "PROFILE_STALE";
    if (profile_.profile_sync_status == "CLOUD_PROFILE_UNAVAILABLE") return "CLOUD_PROFILE_UNAVAILABLE";
    if (profile_.profile_sync_status != "SYNCED") return "CLOUD_PROFILE_UNAVAILABLE";
    if (profile_.profile_fresh_until <= now_epoch_profile()) return "PROFILE_STALE";
    if (profile_.cloud_verified_binding_status == "PENDING_RECEIPT") return "BINDING_PENDING_RECEIPT";
    if (profile_.cloud_verified_binding_status == "PENDING_CHAIN") return "BINDING_PENDING_CHAIN";
    if (profile_.cloud_verified_binding_status == "REVOKED") return "BINDING_REVOKED";
    if (profile_.cloud_verified_binding_status != "ACTIVE") return "BINDING_NOT_ACTIVE";
    return "BINDING_NOT_ACTIVE";
}

nlohmann::json GatewayIdentityManager::profile_json() const {
    return {
        {"gateway_id", profile_.gateway_id},
        {"vehicle_id", profile_.vehicle_id},
        {"public_key_fingerprint", profile_.public_key_fingerprint},
        {"previous_public_key_fingerprint", profile_.previous_public_key_fingerprint},
        {"public_key", profile_.public_key},
        {"private_key_path", profile_.private_key_path},
        {"cloud_base_url", profile_.cloud_base_url},
        {"binding_status", profile_.binding_status},
        {"cloud_verified_binding_status", profile_.cloud_verified_binding_status},
        {"profile_sync_status", profile_.profile_sync_status},
        {"last_profile_sync_at", profile_.last_profile_sync_at},
        {"last_profile_error", profile_.last_profile_error},
        {"profile_fresh_until", profile_.profile_fresh_until},
    };
}

std::map<std::string, std::string> GatewayIdentityManager::sign_request(const std::string& method,
                                                                        const std::string& path,
                                                                        const std::string& body) const {
    std::map<std::string, std::string> headers;
    if (profile_.gateway_id.empty() || profile_.vehicle_id.empty() || profile_.public_key_fingerprint.empty()) {
        return headers;
    }
    if (profile_.private_key_path.empty()) {
        return headers;
    }
    const auto key_json = load_private_key_json(profile_.private_key_path);
    if (key_json.empty() || !key_json.contains("d_b64")) {
        return headers;
    }

    const std::string timestamp = std::to_string(now_epoch_profile());
    const std::string nonce = generate_random_nonce();
    const std::string body_hash = sha256_hex(body);
    // identity_id reuses gateway_id; the cloud middleware accepts any stable
    // identifier the gateway claims to hold.
    const std::string identity_id = profile_.gateway_id;

    const std::string signing_base = aegisdrive::protocol::RequestSigningBase(
        method, path, body_hash, profile_.vehicle_id, profile_.gateway_id,
        identity_id, timestamp, nonce);
    const std::string signature = sign_ecdsa_p256_sha256(key_json, signing_base);
    if (signature.empty()) {
        return headers;
    }

    headers[GatewaySignatureConstants::kHeaderVehicleID] = profile_.vehicle_id;
    headers[GatewaySignatureConstants::kHeaderGatewayID] = profile_.gateway_id;
    headers[GatewaySignatureConstants::kHeaderIdentityID] = identity_id;
    headers[GatewaySignatureConstants::kHeaderTimestamp] = timestamp;
    headers[GatewaySignatureConstants::kHeaderNonce] = nonce;
    headers[GatewaySignatureConstants::kHeaderSignature] = signature;
    headers[GatewaySignatureConstants::kHeaderAlgorithm] = GatewaySignatureConstants::kAlgorithm;
    return headers;
}

std::string GatewayIdentityManager::prove_possession(const std::string& pairing_token,
                                                     const std::string& nonce) const {
    if (profile_.gateway_id.empty() || profile_.public_key_fingerprint.empty() || profile_.private_key_path.empty()) {
        return {};
    }
    const auto key_json = load_private_key_json(profile_.private_key_path);
    if (key_json.empty() || !key_json.contains("d_b64")) {
        return {};
    }
    const std::string signing_base = aegisdrive::protocol::ProofOfPossessionSigningBase(
        profile_.vehicle_id, profile_.gateway_id,
        profile_.public_key_fingerprint, pairing_token, nonce);
    return sign_ecdsa_p256_sha256(key_json, signing_base);
}

}
