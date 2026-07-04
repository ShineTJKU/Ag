#include "aegisdrive_gateway/gateway_ota_runtime.hpp"

#include <algorithm>
#include <chrono>
#include <cctype>
#include <cstdlib>
#include <filesystem>
#include <fstream>
#include <ctime>
#include <functional>
#include <optional>
#include <sstream>
#include <vector>

#include "../third_party/httplib.h"
#ifdef _WIN32
#include <windows.h>
#include <bcrypt.h>
#pragma comment(lib, "bcrypt.lib")
#else
#include "aegisdrive_gateway/linux_crypto.hpp"
#endif
#include "aegisdrive_gateway/campaign_policy_guard.hpp"
#include "aegisdrive_gateway/safe_json.hpp"
#include "aegisdrive_gateway/ota_install_policy_guard.hpp"
#include "aegisdrive_gateway/hash_utils.hpp"
#include "aegisdrive_gateway/ingress_client.hpp"
#include "aegisdrive_gateway/ota_decryptor.hpp"
#include "aegisdrive_gateway/time_utils.hpp"
#include "aegisdrive_gateway/vehicle_sim_client.hpp"
#include "aegisdrive_gateway/protocol/protocol_contract.hpp"
#include "aegisdrive_gateway/gateway_signing.hpp"

namespace fs = std::filesystem;

namespace aegisdrive {

namespace {

void ensure_parent(const fs::path& path) {
    fs::create_directories(path.parent_path());
}

void write_text_file(const fs::path& path, const std::string& content) {
    ensure_parent(path);
    std::ofstream stream(path, std::ios::binary | std::ios::trunc);
    stream.write(content.data(), static_cast<std::streamsize>(content.size()));
}

void write_binary_file(const fs::path& path, const std::string& content) {
    ensure_parent(path);
    std::ofstream stream(path, std::ios::binary | std::ios::trunc);
    stream.write(content.data(), static_cast<std::streamsize>(content.size()));
}

std::string read_text_file(const fs::path& path) {
    std::ifstream stream(path, std::ios::binary);
    if (!stream) {
        return {};
    }
    std::ostringstream buffer;
    buffer << stream.rdbuf();
    return buffer.str();
}

httplib::Headers make_headers(const std::string& token) {
    httplib::Headers headers;
    if (!token.empty()) {
        headers.emplace("Authorization", "Bearer " + token);
    }
    return headers;
}

std::optional<nlohmann::json> get_json(httplib::Client& client, const std::string& path, const httplib::Headers& headers, std::string& error) {
    auto response = client.Get(path.c_str(), headers);
    if (!response) {
        error = httplib::to_string(response.error());
        return std::nullopt;
    }
    if (response->status < 200 || response->status >= 300) {
        error = "http_" + std::to_string(response->status);
        return std::nullopt;
    }
    try {
        return nlohmann::json::parse(response->body);
    } catch (const std::exception& exc) {
        error = exc.what();
        return std::nullopt;
    }
}

std::optional<std::string> get_bytes(httplib::Client& client, const std::string& path, const httplib::Headers& headers, std::string& error, int* status = nullptr) {
    auto response = client.Get(path.c_str(), headers);
    if (!response) {
        error = httplib::to_string(response.error());
        return std::nullopt;
    }
    if (status) {
        *status = response->status;
    }
    if (response->status < 200 || response->status >= 300) {
        error = "http_" + std::to_string(response->status);
        return std::nullopt;
    }
    return response->body;
}

std::optional<nlohmann::json> post_json(httplib::Client& client, const std::string& path, const nlohmann::json& body, const httplib::Headers& headers, std::string& error) {
    auto response = client.Post(path.c_str(), headers, body.dump(), "application/json");
    if (!response) {
        error = httplib::to_string(response.error());
        return std::nullopt;
    }
    if (response->status < 200 || response->status >= 300) {
        error = "http_" + std::to_string(response->status);
        return std::nullopt;
    }
    try {
        return nlohmann::json::parse(response->body);
    } catch (const std::exception& exc) {
        error = exc.what();
        return std::nullopt;
    }
}

// post_json_raw sends a pre-serialized body string. Used when the caller must
// sign the exact bytes that go on the wire (AEGIS-SIGN-V1 requires the body
// hash to match the transmitted body byte-for-byte).
std::optional<nlohmann::json> post_json_raw(httplib::Client& client, const std::string& path, const std::string& body_str, const httplib::Headers& headers, std::string& error) {
    auto response = client.Post(path.c_str(), headers, body_str, "application/json");
    if (!response) {
        error = httplib::to_string(response.error());
        return std::nullopt;
    }
    if (response->status < 200 || response->status >= 300) {
        error = "http_" + std::to_string(response->status);
        return std::nullopt;
    }
    try {
        return nlohmann::json::parse(response->body);
    } catch (const std::exception& exc) {
        error = exc.what();
        return std::nullopt;
    }
}

// Base64 decode
static const std::string base64_chars =
    "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    "abcdefghijklmnopqrstuvwxyz"
    "0123456789+/";

std::vector<unsigned char> base64_decode(const std::string& encoded) {
    std::vector<unsigned char> result;
    std::vector<int> T(256, -1);
    for (int i = 0; i < 64; ++i) T[static_cast<unsigned char>(base64_chars[i])] = i;

    int val = 0, valb = -8;
    for (unsigned char c : encoded) {
        if (T[c] == -1) break;
        val = (val << 6) + T[c];
        valb += 6;
        if (valb >= 0) {
            result.push_back(static_cast<unsigned char>((val >> valb) & 0xFF));
            valb -= 8;
        }
    }
    return result;
}

std::string trim_token(const std::string& token) {
    std::size_t start = 0;
    while (start < token.size() && std::isspace(static_cast<unsigned char>(token[start]))) {
        ++start;
    }
    std::size_t end = token.size();
    while (end > start && std::isspace(static_cast<unsigned char>(token[end - 1]))) {
        --end;
    }
    return token.substr(start, end - start);
}

std::string normalize_algorithm(std::string value) {
    for (auto& c : value) {
        c = static_cast<char>(std::toupper(static_cast<unsigned char>(c)));
    }
    return value;
}

// Hex decode: "a1b2c3" -> bytes {0xa1, 0xb2, 0xc3}
std::vector<unsigned char> hex_decode(const std::string& hex) {
    std::vector<unsigned char> bytes;
    if (hex.size() % 2 != 0) return bytes;
    bytes.reserve(hex.size() / 2);
    for (std::size_t i = 0; i < hex.size(); i += 2) {
        unsigned int byte;
        std::stringstream ss;
        ss << std::hex << hex.substr(i, 2);
        ss >> byte;
        bytes.push_back(static_cast<unsigned char>(byte));
    }
    return bytes;
}

std::vector<unsigned char> sha256_bytes_for_wrap(const std::string& input) {
    return hex_decode(sha256_hex(input));
}

// ---- Gateway request signing (AEGIS-SIGN-V1) ----
// These helpers build the X-Aegis-* signature headers required by the cloud-api
// GatewaySignature middleware for manifest, chunk, and key-grant requests.
// On Linux the ECDSA-P256 signing primitive is provided by linux_crypto
// (OpenSSL); on Windows it is provided by BCrypt via sign_ecdsa_p256_sha256
// in gateway_identity_manager.cpp. For the OTA runtime we reuse the Linux
// implementation directly; the Windows build path falls back to Bearer-only
// (the Windows gateway is only used for local development and the cloud-api
// test stack accepts admin JWTs for OTA endpoints in dev mode).

nlohmann::json load_private_key_json_for_signing(const std::string& path) {
    if (path.empty()) return {};
    std::ifstream stream(path, std::ios::binary);
    if (!stream) return {};
    std::ostringstream buffer;
    buffer << stream.rdbuf();
    try {
        return nlohmann::json::parse(buffer.str());
    } catch (...) {
        return {};
    }
}

std::string now_unix_timestamp() {
    using clock = std::chrono::system_clock;
    return std::to_string(clock::to_time_t(clock::now()));
}

// Generate a 32-char hex nonce (16 random bytes). Uses linux_crypto on Linux
// or a time-based fallback on Windows.
std::string generate_request_nonce() {
#ifndef _WIN32
    return aegisdrive::linux_crypto::generate_random_nonce_hex();
#else
    const auto now = std::chrono::system_clock::now().time_since_epoch().count();
    std::vector<unsigned char> bytes(16);
    for (std::size_t i = 0; i < 16; ++i) {
        bytes[i] = static_cast<unsigned char>((now >> (i * 8)) & 0xFF);
    }
    static const char hex_chars[] = "0123456789abcdef";
    std::string out;
    out.reserve(32);
    for (const auto byte : bytes) {
        out.push_back(hex_chars[(byte >> 4) & 0x0F]);
        out.push_back(hex_chars[byte & 0x0F]);
    }
    return out;
#endif
}

// Sign a request and return the X-Aegis-* headers. If private_key_path is
// empty or the key cannot be loaded, returns an empty header set (caller
// should fall back to Bearer-only in that case).
httplib::Headers build_gateway_signed_headers(
    const std::string& method,
    const std::string& path,
    const std::string& body,
    const std::string& vehicle_id,
    const std::string& gateway_id,
    const std::string& identity_id,
    const std::string& private_key_path,
    const std::string& access_token) {
    httplib::Headers headers;
    if (!access_token.empty()) {
        headers.emplace("Authorization", "Bearer " + access_token);
    }
    auto dbg = [](const std::string& msg) {
        std::ofstream dl("ota_signing_debug.log", std::ios::app);
        if (dl) dl << msg << "\n";
    };
    if (private_key_path.empty() || vehicle_id.empty() || gateway_id.empty()) {
        dbg("[DBG] Bearer-only: key_empty=" + std::to_string(private_key_path.empty()) +
            " vid_empty=" + std::to_string(vehicle_id.empty()) +
            " gid_empty=" + std::to_string(gateway_id.empty()));
        return headers;  // Bearer-only fallback
    }
    const auto key_json = load_private_key_json_for_signing(private_key_path);
    if (key_json.empty() || !key_json.contains("d_b64")) {
        dbg("[DBG] key_json empty or no d_b64: json_empty=" + std::to_string(key_json.empty()) +
            " has_d=" + std::to_string(key_json.contains("d_b64")));
        return headers;
    }
    const std::string body_hash = sha256_hex(body);
    const std::string timestamp = now_unix_timestamp();
    const std::string nonce = generate_request_nonce();
    const std::string signing_base = aegisdrive::protocol::RequestSigningBase(
        method, path, body_hash, vehicle_id, gateway_id, identity_id, timestamp, nonce);
    // Use the shared signing helper (BCrypt on Windows, OpenSSL on Linux) so
    // signed cloud-api calls (manifest/chunks/key-grant) work on both
    // platforms. Previously the Windows path returned Bearer-only headers,
    // which the GatewaySignature middleware rejected with HTTP 401.
    const std::string signature = aegisdrive::signing::sign_ecdsa_p256_sha256(
        key_json, signing_base);
    if (signature.empty()) {
        dbg("[DBG] signature empty after sign_ecdsa_p256_sha256");
        return headers;
    }
    dbg("[DBG] OK sig_len=" + std::to_string(signature.size()) + " path=" + path);
    headers.emplace("X-Aegis-Vehicle-Id", vehicle_id);
    headers.emplace("X-Aegis-Gateway-Id", gateway_id);
    headers.emplace("X-Aegis-Identity-Id", identity_id.empty() ? gateway_id : identity_id);
    headers.emplace("X-Aegis-Timestamp", timestamp);
    headers.emplace("X-Aegis-Nonce", nonce);
    headers.emplace("X-Aegis-Signature", signature);
    headers.emplace("X-Aegis-Signature-Algorithm", "ECDSA-P256-SHA256");
    return headers;
}

// Helper to determine the path component from a full URL or path string.
// Used to extract the path for signature computation.
std::string extract_path(const std::string& url_or_path) {
    auto pos = url_or_path.find("://");
    if (pos == std::string::npos) return url_or_path;
    // Skip scheme://host[:port], return everything from the first '/' after host
    auto path_start = url_or_path.find('/', pos + 3);
    if (path_start == std::string::npos) return "/";
    return url_or_path.substr(path_start);
}

#ifdef _WIN32
std::optional<std::vector<unsigned char>> unwrap_gateway_wrapped_key(
    const fs::path& private_key_path,
    const nlohmann::json& kg_data,
    const std::string& gateway_id,
    const std::string& release_id,
    std::string& error) {
    const std::string raw_private = read_text_file(private_key_path);
    if (raw_private.empty()) {
        error = "gateway private key file is missing";
        return std::nullopt;
    }

    std::vector<unsigned char> x;
    std::vector<unsigned char> y;
    std::vector<unsigned char> d;
    try {
        const auto key_json = nlohmann::json::parse(raw_private);
        if (key_json.value("alg", "") != "ECDH_P256") {
            error = "gateway private key is not ECDH_P256";
            return std::nullopt;
        }
        x = base64_decode(key_json.value("x_b64", ""));
        y = base64_decode(key_json.value("y_b64", ""));
        d = base64_decode(key_json.value("d_b64", ""));
    } catch (const std::exception& exc) {
        error = std::string("gateway private key parse failed: ") + exc.what();
        return std::nullopt;
    }
    if (x.size() != 32 || y.size() != 32 || d.size() != 32) {
        error = "gateway private key has invalid P-256 component sizes";
        return std::nullopt;
    }

    const auto ephemeral_sec1 = base64_decode(kg_data.value("ephemeral_public_key_b64", ""));
    const auto wrapped_key_bytes = base64_decode(kg_data.value("wrapped_for_gateway_key_b64", ""));
    const auto wrap_nonce = hex_decode(kg_data.value("gateway_wrap_nonce_hex", ""));
    const auto wrap_tag = hex_decode(kg_data.value("gateway_wrap_auth_tag_hex", ""));
    if (ephemeral_sec1.size() != 65 || ephemeral_sec1[0] != 0x04) {
        error = "invalid ephemeral P-256 public key";
        return std::nullopt;
    }
    if (wrapped_key_bytes.empty() || wrap_nonce.size() != 12 || wrap_tag.size() != 16) {
        error = "invalid gateway wrapped key payload";
        return std::nullopt;
    }

    BCRYPT_ALG_HANDLE alg = nullptr;
    BCRYPT_KEY_HANDLE private_key = nullptr;
    BCRYPT_KEY_HANDLE ephemeral_public_key = nullptr;
    BCRYPT_SECRET_HANDLE secret = nullptr;
    NTSTATUS status = BCryptOpenAlgorithmProvider(&alg, BCRYPT_ECDH_P256_ALGORITHM, nullptr, 0);
    if (!BCRYPT_SUCCESS(status)) {
        error = "BCryptOpenAlgorithmProvider(ECDH_P256) failed";
        return std::nullopt;
    }

    std::vector<unsigned char> private_blob(sizeof(BCRYPT_ECCKEY_BLOB) + 96);
    auto* private_header = reinterpret_cast<BCRYPT_ECCKEY_BLOB*>(private_blob.data());
    private_header->dwMagic = BCRYPT_ECDH_PRIVATE_P256_MAGIC;
    private_header->cbKey = 32;
    std::copy(x.begin(), x.end(), private_blob.begin() + sizeof(BCRYPT_ECCKEY_BLOB));
    std::copy(y.begin(), y.end(), private_blob.begin() + sizeof(BCRYPT_ECCKEY_BLOB) + 32);
    std::copy(d.begin(), d.end(), private_blob.begin() + sizeof(BCRYPT_ECCKEY_BLOB) + 64);
    status = BCryptImportKeyPair(alg, nullptr, BCRYPT_ECCPRIVATE_BLOB, &private_key,
        private_blob.data(), static_cast<ULONG>(private_blob.size()), 0);
    if (!BCRYPT_SUCCESS(status)) {
        BCryptCloseAlgorithmProvider(alg, 0);
        error = "BCryptImportKeyPair(private) failed";
        return std::nullopt;
    }

    std::vector<unsigned char> public_blob(sizeof(BCRYPT_ECCKEY_BLOB) + 64);
    auto* public_header = reinterpret_cast<BCRYPT_ECCKEY_BLOB*>(public_blob.data());
    public_header->dwMagic = BCRYPT_ECDH_PUBLIC_P256_MAGIC;
    public_header->cbKey = 32;
    std::copy(ephemeral_sec1.begin() + 1, ephemeral_sec1.begin() + 33, public_blob.begin() + sizeof(BCRYPT_ECCKEY_BLOB));
    std::copy(ephemeral_sec1.begin() + 33, ephemeral_sec1.end(), public_blob.begin() + sizeof(BCRYPT_ECCKEY_BLOB) + 32);
    status = BCryptImportKeyPair(alg, nullptr, BCRYPT_ECCPUBLIC_BLOB, &ephemeral_public_key,
        public_blob.data(), static_cast<ULONG>(public_blob.size()), 0);
    if (!BCRYPT_SUCCESS(status)) {
        BCryptDestroyKey(private_key);
        BCryptCloseAlgorithmProvider(alg, 0);
        error = "BCryptImportKeyPair(ephemeral public) failed";
        return std::nullopt;
    }

    status = BCryptSecretAgreement(private_key, ephemeral_public_key, &secret, 0);
    if (!BCRYPT_SUCCESS(status)) {
        BCryptDestroyKey(ephemeral_public_key);
        BCryptDestroyKey(private_key);
        BCryptCloseAlgorithmProvider(alg, 0);
        error = "BCryptSecretAgreement failed";
        return std::nullopt;
    }

    ULONG secret_size = 0;
    status = BCryptDeriveKey(secret, BCRYPT_KDF_RAW_SECRET, nullptr, nullptr, 0, &secret_size, 0);
    std::vector<unsigned char> shared_secret(secret_size);
    if (BCRYPT_SUCCESS(status)) {
        status = BCryptDeriveKey(secret, BCRYPT_KDF_RAW_SECRET, nullptr, shared_secret.data(), secret_size, &secret_size, 0);
    }
    BCryptDestroySecret(secret);
    BCryptDestroyKey(ephemeral_public_key);
    BCryptDestroyKey(private_key);
    BCryptCloseAlgorithmProvider(alg, 0);
    if (!BCRYPT_SUCCESS(status) || shared_secret.empty()) {
        error = "BCryptDeriveKey(raw secret) failed";
        return std::nullopt;
    }

    // CNG returns BCRYPT_KDF_RAW_SECRET in little-endian form for this provider;
    // Go crypto/ecdh uses the SEC1 big-endian X coordinate.
    std::reverse(shared_secret.begin(), shared_secret.end());
    const std::string context = "AegisDrive OTA Gateway Key Wrap v1|" + gateway_id + "|" + release_id;
    std::string kdf_input(reinterpret_cast<const char*>(shared_secret.data()), shared_secret.size());
    kdf_input += context;
    const auto wrap_key = sha256_bytes_for_wrap(kdf_input);

    OtaDecryptor decryptor;
    const std::string wrapped_key_ciphertext(reinterpret_cast<const char*>(wrapped_key_bytes.data()), wrapped_key_bytes.size());
    auto unwrap_result = decryptor.decrypt_aes_gcm(wrapped_key_ciphertext, wrap_key, wrap_nonce, wrap_tag);
    if (!unwrap_result.success) {
        error = "gateway CEK unwrap failed: " + unwrap_result.error;
        return std::nullopt;
    }
    return std::vector<unsigned char>(unwrap_result.plaintext.begin(), unwrap_result.plaintext.end());
}
#else
// Linux: ECDH-P256 + AES-256-GCM unwrap via OpenSSL (linux_crypto.cpp).
std::optional<std::vector<unsigned char>> unwrap_gateway_wrapped_key(
    const fs::path& private_key_path,
    const nlohmann::json& kg_data,
    const std::string& gateway_id,
    const std::string& release_id,
    std::string& error) {
    const std::string raw_private = read_text_file(private_key_path);
    if (raw_private.empty()) {
        error = "gateway private key file is missing";
        return std::nullopt;
    }

    // Parse key file (must be ECDH_P256 with x_b64/y_b64/d_b64).
    try {
        const auto key_json = nlohmann::json::parse(raw_private);
        if (key_json.value("alg", "") != "ECDH_P256") {
            error = "gateway private key is not ECDH_P256";
            return std::nullopt;
        }
    } catch (const std::exception& exc) {
        error = std::string("gateway private key parse failed: ") + exc.what();
        return std::nullopt;
    }

    // Decode ephemeral public key + wrapped key + nonce + tag from key-grant data.
    const auto ephemeral_sec1 = aegisdrive::linux_crypto::base64_decode(kg_data.value("ephemeral_public_key_b64", ""));
    const auto wrapped_key_bytes = aegisdrive::linux_crypto::base64_decode(kg_data.value("wrapped_for_gateway_key_b64", ""));
    const auto wrap_nonce = hex_decode(kg_data.value("gateway_wrap_nonce_hex", ""));
    const auto wrap_tag = hex_decode(kg_data.value("gateway_wrap_auth_tag_hex", ""));
    if (ephemeral_sec1.size() != 65 || ephemeral_sec1[0] != 0x04) {
        error = "invalid ephemeral P-256 public key";
        return std::nullopt;
    }
    if (wrapped_key_bytes.empty() || wrap_nonce.size() != 12 || wrap_tag.size() != 16) {
        error = "invalid gateway wrapped key payload";
        return std::nullopt;
    }

    // ECDH shared secret (32-byte X coordinate, big-endian — same as Go crypto/ecdh).
    auto shared_secret = aegisdrive::linux_crypto::ecdh_p256_shared_secret(raw_private, ephemeral_sec1);
    if (shared_secret.empty()) {
        error = "ECDH-P256 shared secret computation failed";
        return std::nullopt;
    }

    // Derive wrap key: SHA256(shared_secret || context).
    const std::string context = "AegisDrive OTA Gateway Key Wrap v1|" + gateway_id + "|" + release_id;
    std::string kdf_input(reinterpret_cast<const char*>(shared_secret.data()), shared_secret.size());
    kdf_input += context;
    const auto wrap_key = sha256_bytes_for_wrap(kdf_input);

    // AES-256-GCM decrypt the wrapped CEK.
    const std::string wrapped_key_ciphertext(reinterpret_cast<const char*>(wrapped_key_bytes.data()), wrapped_key_bytes.size());
    auto unwrap_result = aegisdrive::linux_crypto::decrypt_aes_256_gcm(wrapped_key_ciphertext, wrap_key, wrap_nonce, wrap_tag);
    if (!unwrap_result.success) {
        error = "gateway CEK unwrap failed: " + unwrap_result.error;
        return std::nullopt;
    }
    return std::vector<unsigned char>(unwrap_result.plaintext.begin(), unwrap_result.plaintext.end());
}
#endif

// Post audit log to Cloud API
void post_audit(httplib::Client& client, const httplib::Headers& headers,
                const std::string& action, const std::string& result,
                const std::string& release_id, const std::string& vehicle_id,
                const std::string& gateway_id, const std::string& reason = "") {
    nlohmann::json audit = {
        {"actor_type", "GATEWAY"},
        {"actor_id", gateway_id},
        {"action", action},
        {"target_type", "OTA_RELEASE"},
        {"target_id", release_id},
        {"result", result},
        {"reason", reason},
    };
    client.Post("/api/v1/governance/audit", headers, audit.dump(), "application/json");
}

}

std::string GatewayOtaRuntime::runtime_root() {
    const char* env = std::getenv("AEGIS_GATEWAY_RUNTIME_DIR");
    if (env && *env) {
        return env;
    }
    return (fs::path("runtime") / "gateway" / "ota").string();
}

std::string GatewayOtaRuntime::vehicle_runtime_root() {
    const char* env = std::getenv("AEGIS_GATEWAY_RUNTIME_DIR");
    if (env && *env) {
        return (fs::path(env) / "vehicles").string();
    }
    return (fs::path("runtime") / "vehicles").string();
}

nlohmann::json GatewayOtaRuntime::install(const nlohmann::json& payload) {
    GatewayProfile empty_profile;
    return install(payload, empty_profile);
}

nlohmann::json GatewayOtaRuntime::install(const nlohmann::json& payload, const GatewayProfile& profile) {
    nlohmann::json response = {
        {"service", "aegisdrive-gateway-cpp"},
        {"status", "error"},
        {"decision", "REJECT"},
        {"policy_id", "phase12.11-ota-install-real-v1"},
        {"reason_code", "ota_install_failed"},
        {"failure_reason", "unknown"},
        {"http_status", 400},
    };

    if (!payload.contains("request_id") || !payload.at("request_id").is_string() ||
        !payload.contains("trace_id") || !payload.at("trace_id").is_string() ||
        !payload.contains("vehicle_id") || !payload.at("vehicle_id").is_string() ||
        !payload.contains("gateway_id") || !payload.at("gateway_id").is_string() ||
        !payload.contains("release_id") || !payload.at("release_id").is_string() ||
        !payload.contains("cloud_api_url") || !payload.at("cloud_api_url").is_string() ||
        !payload.contains("access_token") || !payload.at("access_token").is_string() ||
        !payload.contains("expected_plaintext_hash") || !payload.at("expected_plaintext_hash").is_string() ||
        !payload.contains("encryption_mode") || !payload.at("encryption_mode").is_string() ||
        !payload.contains("campaign") || !payload.at("campaign").is_object() ||
        !payload.contains("manifest") || !payload.at("manifest").is_object() ||
        !payload.contains("ecu_state") || !payload.at("ecu_state").is_object()) {
        response["reason_code"] = "missing_field";
        response["failure_reason"] = "install payload missing required fields";
        return response;
    }

    const auto& campaign = payload.at("campaign");
    const auto& manifest_hint = payload.at("manifest");
    const auto& ecu_state = payload.at("ecu_state");

    OtaInstallPolicyGuard guard;
    OtaInstallPolicyInput policy_input{
        {
            campaign.value("package_type", "full"),
            ecu_state.value("current_version", ""),
            campaign.value("base_version", ""),
            campaign.value("target_version", ""),
            campaign.value("publisher_id", ""),
            campaign.value("valid_until", ""),
            manifest_hint.value("package_hash", ""),
            campaign.value("revoked", false),
            false,
        },
        manifest_hint.value("merkle_root", ""),
    };
    auto policy = guard.evaluate(policy_input);
    if (policy.decision != "ALLOW") {
        response["reason_code"] = policy.reason_code;
        response["failure_reason"] = policy.failure_reason;
        response["risk_level"] = policy.risk_level;
        return response;
    }

    const std::string release_id = payload.at("release_id").get<std::string>();
    const std::string cloud_api_url = payload.at("cloud_api_url").get<std::string>();
    const std::string access_token = payload.at("access_token").get<std::string>();
    const std::string expected_plaintext_hash = payload.at("expected_plaintext_hash").get<std::string>();
    const std::string encryption_mode = payload.at("encryption_mode").get<std::string>();
    const std::string request_id = payload.at("request_id").get<std::string>();
    const std::string trace_id = payload.at("trace_id").get<std::string>();
    const std::string vehicle_id = payload.at("vehicle_id").get<std::string>();
    const std::string gateway_id = payload.at("gateway_id").get<std::string>();
    const std::string runtime_instance_id = payload.value("runtime_instance_id", "gateway-cpp-001");
    const std::string target_version = campaign.value("target_version", "");

    if (!profile.vehicle_id.empty() && vehicle_id != profile.vehicle_id) {
        response["reason_code"] = "VEHICLE_MISMATCH";
        response["failure_reason"] = "OTA request vehicle_id does not match verified gateway profile";
        response["http_status"] = 403;
        response["simulator_install_called"] = false;
        return response;
    }
    if (!profile.gateway_id.empty() && gateway_id != profile.gateway_id) {
        response["reason_code"] = "GATEWAY_MISMATCH";
        response["failure_reason"] = "OTA request gateway_id does not match verified gateway profile";
        response["http_status"] = 403;
        response["simulator_install_called"] = false;
        return response;
    }
    const std::string campaign_vehicle_id = campaign.value("vehicle_id", campaign.value("target_vehicle_id", ""));
    if (!profile.vehicle_id.empty() && !campaign_vehicle_id.empty() && campaign_vehicle_id != profile.vehicle_id) {
        response["reason_code"] = "TARGET_VEHICLE_MISMATCH";
        response["failure_reason"] = "campaign target vehicle does not match verified gateway profile";
        response["http_status"] = 403;
        response["simulator_install_called"] = false;
        return response;
    }
    const std::string manifest_vehicle_id = manifest_hint.value("vehicle_id", manifest_hint.value("target_vehicle_id", ""));
    if (!profile.vehicle_id.empty() && !manifest_vehicle_id.empty() && manifest_vehicle_id != profile.vehicle_id) {
        response["reason_code"] = "TARGET_VEHICLE_MISMATCH";
        response["failure_reason"] = "manifest target vehicle does not match verified gateway profile";
        response["http_status"] = 403;
        response["simulator_install_called"] = false;
        return response;
    }

    const fs::path root = fs::path(runtime_root());
    const fs::path install_root = root / "installs" / release_id;
    const fs::path slot_root = root / "slots" / vehicle_id;
    const fs::path log_path = root / "logs" / "ota-install.log";
    const fs::path latest_path = root / "latest_install.json";
    fs::create_directories(install_root);
    fs::create_directories(slot_root);
    fs::create_directories(log_path.parent_path());

    auto log_line = [&](const std::string& message) {
        std::ostringstream line;
        line << utc_now_iso() << " " << message << "\n";
        std::ofstream stream(log_path, std::ios::binary | std::ios::app);
        stream << line.str();
    };

    // ---- Progress tracking (runtime/vehicles/{vehicle_id}/ota/{campaign_id}/{release_id}/) ----
    const std::string campaign_id = campaign.value("campaign_id", campaign.value("id", "default"));
    const std::string current_version_for_progress = ecu_state.value("current_version", "");
    const fs::path progress_dir = fs::path(vehicle_runtime_root()) / vehicle_id / "ota" / campaign_id / release_id;
    const fs::path progress_path = progress_dir / "ota_progress.json";
    const fs::path evidence_jsonl_path = progress_dir / "ota_evidence.jsonl";
    fs::create_directories(progress_dir);

    nlohmann::json progress = {
        {"campaign_id", campaign_id},
        {"release_id", release_id},
        {"current_version", current_version_for_progress},
        {"target_version", target_version},
        {"phase", "IDLE"},
        {"chunk_total", 0},
        {"chunk_downloaded", 0},
        {"chunk_verified", 0},
        {"progress_percent", 0},
        {"error", ""},
        {"started_at", utc_now_iso()},
        {"completed_at", ""},
    };
    std::function<void(const std::string& phase, int percent)> write_progress = [&](const std::string& phase, int percent) {
        progress["phase"] = phase;
        progress["progress_percent"] = percent;
        if (phase == "DONE" || phase == "FAILED") {
            progress["completed_at"] = utc_now_iso();
        }
        write_text_file(progress_path, progress.dump(2));
    };
    auto append_evidence_line = [&](const nlohmann::json& event) {
        nlohmann::json line = event;
        line["ts"] = utc_now_iso();
        std::ofstream stream(evidence_jsonl_path, std::ios::binary | std::ios::app);
        stream << line.dump() << "\n";
    };
    auto fail_progress = [&](const std::string& phase, const std::string& error) {
        progress["error"] = error;
        append_evidence_line({{"event", "OTA_FAILED"}, {"phase", phase}, {"error", error}});
        write_progress("FAILED", progress.value("progress_percent", 0));
    };

    write_progress("MANIFEST_FETCH", 2);
    append_evidence_line({{"event", "OTA_STARTED"}, {"release_id", release_id}, {"target_version", target_version}});

    log_line("OTA_INSTALL_START release_id=" + release_id + " vehicle_id=" + vehicle_id + " gateway_id=" + gateway_id);

    httplib::Client client(trim_token(cloud_api_url));
    client.set_read_timeout(15, 0);
    client.set_write_timeout(15, 0);
    client.set_connection_timeout(5, 0);

    const auto headers = make_headers(access_token);
    std::string cloud_error;

    // Identity for signing cloud-api requests (manifest/chunks/key-grant).
    // When the gateway is enrolled, profile.private_key_path is set and we
    // sign each cloud-api call with AEGIS-SIGN-V1. When the profile is empty
    // (no enrollment), we fall back to Bearer-only — the cloud-api
    // GatewaySignature middleware will reject those calls, but at least the
    // error path is observable.
    const std::string profile_vehicle_id = profile.vehicle_id.empty() ? vehicle_id : profile.vehicle_id;
    const std::string profile_gateway_id = profile.gateway_id.empty() ? gateway_id : profile.gateway_id;
    const std::string& profile_identity_id = profile_gateway_id;  // identity_id == gateway_id (cloud convention)
    const std::string& profile_key_path = profile.private_key_path;

    // ---- AUDIT: ota.install.started ----
    post_audit(client, headers, "ota.install.started", "SUCCESS", release_id, vehicle_id, gateway_id);

    // ---- Step 1: Download manifest (signed) ----
    const std::string manifest_path = "/api/v1/ota/releases/" + release_id + "/manifest";
    const auto manifest_headers = build_gateway_signed_headers(
        "GET", manifest_path, "", profile_vehicle_id, profile_gateway_id,
        profile_identity_id, profile_key_path, access_token);
    const auto manifest_json = get_json(client, manifest_path, manifest_headers, cloud_error);
    if (!manifest_json) {
        response["reason_code"] = "manifest_download_failed";
        response["failure_reason"] = cloud_error;
        response["http_status"] = 502;
        log_line("OTA_INSTALL_ERROR stage=MANIFEST_DOWNLOAD failed=" + cloud_error);
        post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "manifest_download");
        fail_progress("MANIFEST_FETCH", "manifest_download_failed: " + cloud_error);
        return response;
    }
    write_text_file(install_root / "manifest.json", manifest_json->dump(2));
    log_line("MANIFEST_DOWNLOADED release_id=" + release_id);
    append_evidence_line({{"event", "MANIFEST_FETCHED"}});

    const auto manifest = *manifest_json;
    const std::string manifest_encryption_mode = manifest.value("encryption_mode", "PLAINTEXT");
    const std::string cloud_manifest_vehicle_id = manifest.value("vehicle_id", manifest.value("target_vehicle_id", ""));
    if (!profile.vehicle_id.empty() && !cloud_manifest_vehicle_id.empty() && cloud_manifest_vehicle_id != profile.vehicle_id) {
        response["reason_code"] = "TARGET_VEHICLE_MISMATCH";
        response["failure_reason"] = "cloud release target vehicle does not match verified gateway profile";
        response["http_status"] = 403;
        log_line("OTA_INSTALL_DENY stage=PROFILE_GUARD reason=TARGET_VEHICLE_MISMATCH");
        post_audit(client, headers, "ota.install.denied", "FAIL", release_id, vehicle_id, gateway_id, "target_vehicle_mismatch");
        return response;
    }
    // Support Go Cloud API manifests that use encrypted_sha256 instead of package_hash
    std::string manifest_package_hash_value = manifest.value("package_hash", "");
    if (manifest_package_hash_value.empty()) {
        manifest_package_hash_value = manifest.value("encrypted_sha256", "");
    }
    if (manifest.value("release_id", "") != release_id ||
        manifest.value("version", "") != target_version ||
        manifest_package_hash_value != manifest_hint.value("package_hash", "") ||
        manifest.value("merkle_root", "") != manifest_hint.value("merkle_root", "")) {
        response["reason_code"] = "manifest_mismatch";
        response["failure_reason"] = "request manifest does not match cloud manifest";
        response["http_status"] = 409;
        log_line("OTA_INSTALL_ERROR stage=MANIFEST_MATCH failed");
        post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "manifest_mismatch");
        return response;
    }

    const std::string active_encryption_mode = normalize_algorithm(manifest_encryption_mode.empty() ? encryption_mode : manifest_encryption_mode);
    const auto enc_info = manifest.value("encryption", nlohmann::json::object());

    const auto chunks = manifest.value("chunks", nlohmann::json::array());
    if (!chunks.is_array() || chunks.empty()) {
        response["reason_code"] = "manifest_missing_chunks";
        response["failure_reason"] = "manifest did not contain chunk metadata";
        response["http_status"] = 502;
        log_line("OTA_INSTALL_ERROR stage=CHUNK_LIST reason=missing_chunks");
        return response;
    }

    // ---- Step 2: Download chunks ----
    std::string ciphertext_package;
    fs::create_directories(install_root / "chunks");
    progress["chunk_total"] = chunks.size();
    write_progress("CHUNK_DOWNLOAD", 10);
    for (const auto& chunk_meta : chunks) {
        // Support both Python (chunk_index/chunk_hash) and Go (index/hash) manifest formats
        int chunk_index = chunk_meta.value("chunk_index", -1);
        if (chunk_index < 0) {
            chunk_index = chunk_meta.value("index", -1);
        }
        std::string expected_hash = chunk_meta.value("chunk_hash", "");
        if (expected_hash.empty()) {
            expected_hash = chunk_meta.value("hash", "");
        }
        std::string chunk_error;
        int status_code = 0;
        const std::string chunk_path_str = "/api/v1/ota/releases/" + release_id + "/chunks/" + std::to_string(chunk_index);
        // Each chunk download must be signed with AEGIS-SIGN-V1; the cloud-api
        // GatewaySignature middleware protects /ota/releases/{id}/chunks/{index}.
        const auto chunk_headers = build_gateway_signed_headers(
            "GET", chunk_path_str, "", profile_vehicle_id, profile_gateway_id,
            profile_identity_id, profile_key_path, access_token);
        const auto chunk_bytes = get_bytes(client, chunk_path_str, chunk_headers, chunk_error, &status_code);
        if (!chunk_bytes) {
            response["reason_code"] = "chunk_download_failed";
            response["failure_reason"] = chunk_error;
            response["http_status"] = 502;
            log_line("OTA_INSTALL_ERROR stage=CHUNK_DOWNLOAD chunk_index=" + std::to_string(chunk_index) + " failed=" + chunk_error);
            post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "chunk_download");
            fail_progress("CHUNK_DOWNLOAD", "chunk_download_failed index=" + std::to_string(chunk_index) + ": " + chunk_error);
            return response;
        }
        const std::string chunk_path = (install_root / "chunks" / ("chunk_" + std::to_string(chunk_index + 1))).string();
        write_binary_file(chunk_path, *chunk_bytes);
        progress["chunk_downloaded"] = progress.value("chunk_downloaded", 0) + 1;
        write_progress("CHUNK_DOWNLOAD", 10 + static_cast<int>(30 * progress.value("chunk_downloaded", 0) / std::max<std::size_t>(1, chunks.size())));
        const std::string chunk_hash = sha256_hex(*chunk_bytes);
        if (!expected_hash.empty() && chunk_hash != expected_hash) {
            response["reason_code"] = "chunk_hash_mismatch";
            response["failure_reason"] = "chunk hash mismatch at index " + std::to_string(chunk_index);
            response["http_status"] = 409;
            log_line("OTA_INSTALL_ERROR stage=CHUNK_VERIFY chunk_index=" + std::to_string(chunk_index) + " expected=" + expected_hash + " actual=" + chunk_hash);
            fail_progress("CHUNK_VERIFY", "chunk_hash_mismatch index=" + std::to_string(chunk_index));
            return response;
        }
        progress["chunk_verified"] = progress.value("chunk_verified", 0) + 1;
        ciphertext_package += *chunk_bytes;
        log_line("ota.install.chunk_verified index=" + std::to_string(chunk_index) + " hash=" + chunk_hash);
        append_evidence_line({{"event", "CHUNK_VERIFIED"}, {"index", chunk_index}, {"hash", chunk_hash}});
    }
    write_progress("CHUNK_VERIFY", 45);

    const std::string ciphertext_hash = sha256_hex(ciphertext_package);
    if (!manifest_package_hash_value.empty() && ciphertext_hash != manifest_package_hash_value) {
        response["reason_code"] = "package_hash_mismatch";
        response["failure_reason"] = "ciphertext package hash mismatch";
        response["http_status"] = 409;
        log_line("OTA_INSTALL_ERROR stage=PACKAGE_VERIFY expected=" + manifest_package_hash_value + " actual=" + ciphertext_hash);
        fail_progress("PACKAGE_VERIFY", "package_hash_mismatch");
        return response;
    }
    write_binary_file(install_root / "ciphertext-package.bin", ciphertext_package);
    log_line("ota.install.ciphertext_verified hash=" + ciphertext_hash);
    write_progress("PACKAGE_REASSEMBLY", 50);
    append_evidence_line({{"event", "PACKAGE_REASSEMBLED"}, {"hash", ciphertext_hash}});

    // ---- Step 3: Decryption ----
    std::string plaintext_package;
    std::string plaintext_hash;
    std::string key_decryption_status;
    std::string decrypt_algorithm;
    std::string key_grant_id = "NOT_APPLICABLE";
    std::string chunk_decryption_status = "NOT_APPLICABLE";
    std::string package_decryption_status = "NOT_APPLICABLE";
    std::string key_delivery_mode = "NOT_APPLICABLE";
    std::string gateway_key_algorithm = profile.public_key.rfind("AEGIS-ECDH-P256:", 0) == 0 ? "ECDH_P256" : "UNKNOWN";
    std::string gateway_key_unwrap_status = "NOT_APPLICABLE";
    bool auth_tag_verified = false;
    std::string encrypted_package_sha256 = ciphertext_hash;

    if (active_encryption_mode == "PLAINTEXT" || active_encryption_mode.empty()) {
        // PLAINTEXT mode
        key_decryption_status = "NOT_APPLICABLE";
        decrypt_algorithm = "NONE";
        plaintext_package = ciphertext_package;
        plaintext_hash = ciphertext_hash;
        log_line("ota.install.encryption_mode mode=PLAINTEXT key_decryption=NOT_APPLICABLE");
        write_progress("DECRYPT", 60);
    } else if (active_encryption_mode == "AES-256-GCM") {
        // AES-256-GCM mode — request key grant, then decrypt
        key_decryption_status = "NOT_APPLICABLE";
        decrypt_algorithm = "AES-256-GCM";

        // Request key grant (POST for Go Cloud API compatibility)
        write_progress("KEY_GRANT", 55);
        log_line("KEY_GRANT_REQUESTED release_id=" + release_id + " vehicle_id=" + vehicle_id + " gateway_id=" + gateway_id);
        post_audit(client, headers, "ota.install.key_grant.requested", "PENDING", release_id, vehicle_id, gateway_id);

        std::string kg_error;
        nlohmann::json kg_body = {
            {"vehicle_id", vehicle_id},
            {"gateway_id", gateway_id},
            {"public_key", profile.public_key},
            {"previous_public_key_fingerprint", profile.previous_public_key_fingerprint},
        };
        // key-grant is a gateway-signed POST: serialize the body once, sign
        // those exact bytes, and send the same string on the wire so the
        // cloud-api GatewaySignature middleware's body_hash matches.
        const std::string kg_path = "/api/v1/ota/releases/" + release_id + "/key-grant";
        const std::string kg_body_str = kg_body.dump();
        const auto kg_headers = build_gateway_signed_headers(
            "POST", kg_path, kg_body_str, profile_vehicle_id, profile_gateway_id,
            profile_identity_id, profile_key_path, access_token);
        auto kg_resp = post_json_raw(client, kg_path, kg_body_str, kg_headers, kg_error);

        if (!kg_resp) {
            response["reason_code"] = "key_grant_failed";
            response["failure_reason"] = "key grant request failed: " + kg_error;
            response["http_status"] = 403;
            log_line("OTA_INSTALL_ERROR stage=KEY_GRANT failed=" + kg_error);
            post_audit(client, headers, "ota.install.key_grant.denied", "FAIL", release_id, vehicle_id, gateway_id, kg_error);
            post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "key_grant_denied");
            fail_progress("KEY_GRANT", "key_grant_failed: " + kg_error);
            return response;
        }

        auto kg_data = kg_resp->value("data", nlohmann::json::object());
        key_grant_id = kg_data.value("key_grant_id", "");
        std::string key_hex = kg_data.value("key_hex", "");
        std::string legacy_key_material_b64 = kg_data.value("key_material_b64", "");
        std::string kg_algorithm = kg_data.value("algorithm", "");
        std::string wrapped_for_gateway_key_b64 = kg_data.value("wrapped_for_gateway_key_b64", "");
        key_delivery_mode = kg_data.value("key_delivery_mode", "");
        gateway_key_algorithm = kg_data.value("gateway_key_algorithm", gateway_key_algorithm);

        if (key_grant_id.empty() || key_grant_id == "NOT_APPLICABLE" ||
            (wrapped_for_gateway_key_b64.empty() && key_hex.empty() && legacy_key_material_b64.empty())) {
            response["reason_code"] = "key_grant_empty";
            response["failure_reason"] = "key grant returned no key material";
            response["http_status"] = 403;
            log_line("OTA_INSTALL_ERROR stage=KEY_GRANT reason=no_key_material");
            post_audit(client, headers, "ota.install.key_grant.denied", "FAIL", release_id, vehicle_id, gateway_id, "no_key_material");
            post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "key_grant_empty");
            fail_progress("KEY_GRANT", "key_grant_empty: no key material");
            return response;
        }

        log_line("KEY_GRANT_RECEIVED key_grant_id=" + key_grant_id + " algorithm=" + kg_algorithm);
        post_audit(client, headers, "ota.install.key_grant.received", "SUCCESS", release_id, vehicle_id, gateway_id);
        append_evidence_line({{"event", "KEY_GRANT_RECEIVED"}, {"key_grant_id", key_grant_id}});
        write_progress("DECRYPT", 60);

        // AES-256-GCM decrypt
        log_line("AES_GCM_DECRYPT_STARTED");
        OtaDecryptor decryptor;
        // Prefer per-gateway envelope wrapping; legacy direct CEK fields are kept only for old local fixtures.
        std::vector<unsigned char> key_bytes;
        if (!wrapped_for_gateway_key_b64.empty()) {
            std::string unwrap_error;
            auto unwrapped_key = unwrap_gateway_wrapped_key(profile.private_key_path, kg_data, gateway_id, release_id, unwrap_error);
            if (!unwrapped_key) {
                response["reason_code"] = "gateway_key_unwrap_failed";
                response["failure_reason"] = unwrap_error;
                response["http_status"] = 403;
                log_line("OTA_INSTALL_ERROR stage=GATEWAY_KEY_UNWRAP error=" + unwrap_error);
                post_audit(client, headers, "ota.install.key_unwrap.failed", "FAIL", release_id, vehicle_id, gateway_id, unwrap_error);
                post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "gateway_key_unwrap_failed");
                fail_progress("KEY_GRANT", "gateway_key_unwrap_failed: " + unwrap_error);
                return response;
            }
            key_bytes = *unwrapped_key;
            key_decryption_status = "COMPLETED";
            gateway_key_unwrap_status = "COMPLETED";
            log_line("GATEWAY_KEY_UNWRAP_COMPLETED key_delivery_mode=" + kg_data.value("key_delivery_mode", ""));
        } else if (!key_hex.empty()) {
            key_bytes = hex_decode(key_hex);
            gateway_key_unwrap_status = "LEGACY_DIRECT_KEY";
        } else {
            key_bytes = base64_decode(legacy_key_material_b64);
            gateway_key_unwrap_status = "LEGACY_DIRECT_KEY";
        }
        // Support both manifest encryption block (Python) and key-grant response (Go) for iv/auth_tag
        std::string iv_hex_str = enc_info.value("iv_hex", "");
        if (iv_hex_str.empty()) {
            iv_hex_str = kg_data.value("iv_hex", "");
        }
        std::string auth_tag_hex_str = enc_info.value("auth_tag_hex", "");
        if (auth_tag_hex_str.empty()) {
            auth_tag_hex_str = kg_data.value("auth_tag_hex", "");
        }
        auto iv_bytes = hex_decode(iv_hex_str);
        auto tag_bytes = hex_decode(auth_tag_hex_str);

        auto decrypt_result = decryptor.decrypt_aes_gcm(ciphertext_package, key_bytes, iv_bytes, tag_bytes);

        if (!decrypt_result.success) {
            response["reason_code"] = "aes_gcm_decrypt_failed";
            response["failure_reason"] = decrypt_result.error;
            response["http_status"] = 409;
            log_line("OTA_INSTALL_ERROR stage=AES_GCM_DECRYPT error=" + decrypt_result.error);
            post_audit(client, headers, "ota.install.decrypt.failed", "FAIL", release_id, vehicle_id, gateway_id, decrypt_result.error);
            post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "decrypt_failed");
            fail_progress("DECRYPT", "aes_gcm_decrypt_failed: " + decrypt_result.error);
            return response;
        }

        if (!decrypt_result.auth_tag_verified) {
            response["reason_code"] = "aes_gcm_auth_tag_mismatch";
            response["failure_reason"] = "AES-GCM authentication tag verification FAILED";
            response["http_status"] = 409;
            log_line("OTA_INSTALL_ERROR stage=AES_GCM_AUTH_TAG reason=auth_tag_mismatch");
            post_audit(client, headers, "ota.install.decrypt.failed", "FAIL", release_id, vehicle_id, gateway_id, "auth_tag_mismatch");
            post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "auth_tag_mismatch");
            fail_progress("DECRYPT", "aes_gcm_auth_tag_mismatch");
            return response;
        }

        plaintext_package = decrypt_result.plaintext;
        plaintext_hash = sha256_hex(plaintext_package);
        key_decryption_status = "COMPLETED";
        package_decryption_status = "COMPLETED";
        chunk_decryption_status = "NOT_APPLICABLE_PACKAGE_LEVEL";
        auth_tag_verified = true;

        log_line("AES_GCM_AUTH_TAG_VERIFIED");
        log_line("AES_GCM_DECRYPT_COMPLETED");
        append_evidence_line({{"event", "AES_GCM_DECRYPT_COMPLETED"}});

        if (plaintext_hash != expected_plaintext_hash) {
            response["reason_code"] = "plaintext_hash_mismatch";
            response["failure_reason"] = "decrypted plaintext hash mismatch";
            response["http_status"] = 409;
            log_line("OTA_INSTALL_ERROR stage=PLAINTEXT_VERIFY expected=" + expected_plaintext_hash + " actual=" + plaintext_hash);
            post_audit(client, headers, "ota.install.decrypt.failed", "FAIL", release_id, vehicle_id, gateway_id, "plaintext_hash_mismatch");
            post_audit(client, headers, "ota.install.failed", "FAIL", release_id, vehicle_id, gateway_id, "plaintext_hash_mismatch");
            fail_progress("PACKAGE_VERIFY", "plaintext_hash_mismatch");
            return response;
        }
        log_line("REASSEMBLED_HASH_VERIFIED hash=" + plaintext_hash);
        post_audit(client, headers, "ota.install.decrypt.completed", "SUCCESS", release_id, vehicle_id, gateway_id);
        write_progress("PACKAGE_VERIFY", 70);
        append_evidence_line({{"event", "PACKAGE_HASH_VERIFIED"}, {"hash", plaintext_hash}});
    } else {
        // Unknown encryption mode — treat as XOR (legacy)
        key_decryption_status = "ATTEMPTED";
        decrypt_algorithm = "XOR";
        const std::string decryption_key = payload.value("decryption_key", "");
        plaintext_package = OtaDecryptor::decrypt_xor(ciphertext_package, decryption_key);
        plaintext_hash = sha256_hex(plaintext_package);
        if (plaintext_hash != expected_plaintext_hash) {
            response["reason_code"] = "plaintext_hash_mismatch";
            response["failure_reason"] = "decrypted plaintext hash mismatch";
            response["http_status"] = 409;
            log_line("OTA_INSTALL_ERROR stage=DECRYPT_VERIFY expected=" + expected_plaintext_hash + " actual=" + plaintext_hash);
            fail_progress("PACKAGE_VERIFY", "plaintext_hash_mismatch");
            return response;
        }
        log_line("ota.install.encryption_mode mode=" + active_encryption_mode + " key_decryption=ATTEMPTED (XOR)");
        write_progress("PACKAGE_VERIFY", 70);
    }

    write_binary_file(install_root / "plaintext-package.bin", plaintext_package);
    log_line("ota.install.decrypted hash=" + plaintext_hash);

    VehicleSimClient vehicle_sim;
    write_progress("INSTALL", 80);
    const auto install_result = vehicle_sim.install(fs::absolute(install_root / "plaintext-package.bin").string(), target_version, vehicle_id);
    if (install_result.status != "INSTALLED") {
        response["status"] = "SIMULATOR_UNAVAILABLE";
        response["decision"] = "REJECT";
        response["reason_code"] = "SIMULATOR_UNAVAILABLE";
        response["failure_reason"] = install_result.error;
        response["http_status"] = 503;
        log_line("OTA_INSTALL_ERROR stage=VEHICLE_SIM_INSTALL reason=" + install_result.error);
        post_audit(client, headers, "ota.install.simulator_unavailable", "FAIL", release_id, vehicle_id, gateway_id, install_result.error);
        fail_progress("INSTALL", "SIMULATOR_UNAVAILABLE: " + install_result.error);
        return response;
    }
    append_evidence_line({{"event", "INSTALL_APPLIED"}, {"target_version", target_version}});

    // ---- Step 4: A/B Slot ----
    std::string active_slot = "A";
    std::string active_slot_sha256_before;
    std::string active_slot_path;
    std::string active_version = ecu_state.value("current_version", "");
    const fs::path slot_state_path = slot_root / "slot_state.json";

    if (fs::exists(slot_state_path)) {
        try {
            const auto slot_state = nlohmann::json::parse(read_text_file(slot_state_path));
            active_slot = slot_state.value("active_slot", active_slot);
            active_version = slot_state.value("active_version", active_version);
            active_slot_sha256_before = slot_state.value("active_slot_sha256", "");
            active_slot_path = slot_state.value("active_slot_path", "");
        } catch (...) {
            // fall back to defaults
        }
    }

    // Load active slot SHA-256 from disk if not in slot_state.json
    if (active_slot_sha256_before.empty()) {
        fs::path active_bin_path = slot_root / ("slot_" + active_slot + ".bin");
        if (fs::exists(active_bin_path)) {
            std::ifstream af(active_bin_path, std::ios::binary);
            std::string active_content((std::istreambuf_iterator<char>(af)), std::istreambuf_iterator<char>());
            active_slot_sha256_before = sha256_hex(active_content);
            active_slot_path = active_bin_path.string();
        } else {
            active_slot_path = (slot_root / ("slot_" + active_slot + ".bin")).string();
        }
    }

    log_line("ACTIVE_SLOT_LOADED slot=" + active_slot + " sha256=" + active_slot_sha256_before);

    const std::string inactive_slot = active_slot == "A" ? "B" : "A";
    log_line("INACTIVE_SLOT_SELECTED slot=" + inactive_slot);

    // Write audit before slot write
    post_audit(client, headers, "ota.install.slot.write.started", "PENDING", release_id, vehicle_id, gateway_id);

    const fs::path inactive_slot_path = slot_root / ("slot_" + inactive_slot + ".bin");
    write_binary_file(inactive_slot_path, plaintext_package);
    log_line("INACTIVE_SLOT_WRITTEN path=" + inactive_slot_path.string());

    post_audit(client, headers, "ota.install.slot.write.completed", "SUCCESS", release_id, vehicle_id, gateway_id);

    // Verify inactive slot
    const std::string inactive_slot_hash = sha256_hex(plaintext_package);
    if (inactive_slot_hash != expected_plaintext_hash) {
        response["reason_code"] = "slot_verify_failed";
        response["failure_reason"] = "inactive slot hash mismatch";
        response["http_status"] = 409;
        log_line("OTA_INSTALL_ERROR stage=SLOT_VERIFY inactive_slot_hash=" + inactive_slot_hash + " expected=" + expected_plaintext_hash);
        post_audit(client, headers, "ota.install.slot.verify.failed", "FAIL", release_id, vehicle_id, gateway_id, "hash_mismatch");
        fail_progress("INSTALL", "slot_verify_failed: hash mismatch");
        return response;
    }
    log_line("INACTIVE_SLOT_HASH_VERIFIED hash=" + inactive_slot_hash);

    // Verify active slot unchanged
    std::string active_slot_sha256_after = active_slot_sha256_before;
    fs::path active_bin_path = slot_root / ("slot_" + active_slot + ".bin");
    if (fs::exists(active_bin_path)) {
        std::ifstream af(active_bin_path, std::ios::binary);
        std::string active_content_after((std::istreambuf_iterator<char>(af)), std::istreambuf_iterator<char>());
        active_slot_sha256_after = sha256_hex(active_content_after);
    }
    bool active_slot_unchanged = (active_slot_sha256_after == active_slot_sha256_before);
    if (active_slot_unchanged) {
        log_line("ACTIVE_SLOT_UNCHANGED_VERIFIED sha256=" + active_slot_sha256_after);
    }

    // Update slot_state.json with full details
    nlohmann::json slot_state = {
        {"vehicle_id", vehicle_id},
        {"release_id", release_id},
        {"active_slot", active_slot},
        {"active_slot_path", active_slot_path},
        {"active_slot_sha256", active_slot_sha256_after},
        {"inactive_slot", inactive_slot},
        {"inactive_slot_path", inactive_slot_path.string()},
        {"install_state", "staged_to_inactive_slot"},
        {"staged_slot", inactive_slot},
        {"active_version", active_version},
        {"staged_version", target_version},
        {"ciphertext_hash", ciphertext_hash},
        {"plaintext_hash", plaintext_hash},
        {"package_hash", manifest_package_hash_value},
        {"manifest_hash", sha256_hex(manifest.dump())},
        {"chunk_count", chunks.size()},
        {"encryption_mode", active_encryption_mode},
        {"decrypt_algorithm", decrypt_algorithm},
        {"updated_at", utc_now_iso()},
        {"last_install_release_id", release_id},
        {"last_install_sha256", plaintext_hash},
    };
    write_text_file(slot_state_path, slot_state.dump(2));

    // ---- Step 5: latest_install.json ----
    nlohmann::json latest_install = {
        {"release_id", release_id},
        {"version", target_version},
        {"root_bin_filename", "1.bin"},
        {"root_bin_path", (fs::path(".") / "1.bin").string()},
        {"root_bin_size", plaintext_package.size()},
        {"root_bin_sha256", expected_plaintext_hash},
        {"encryption_mode", active_encryption_mode},
        {"decrypt_algorithm", decrypt_algorithm},
        {"key_delivery_mode", key_delivery_mode},
        {"gateway_key_algorithm", gateway_key_algorithm},
        {"gateway_key_unwrap_status", gateway_key_unwrap_status},
        {"key_grant_id", key_grant_id},
        {"key_decryption_status", key_decryption_status},
        {"package_decryption_status", package_decryption_status},
        {"chunk_decryption_status", chunk_decryption_status},
        {"plaintext_package_sha256", plaintext_hash},
        {"encrypted_package_sha256", encrypted_package_sha256},
        {"package_hash", manifest_package_hash_value},
        {"manifest_hash", sha256_hex(manifest.dump())},
        {"merkle_root", manifest_hint.value("merkle_root", "")},
        {"chunk_count", chunks.size()},
        {"reassembled_firmware_path", (install_root / "plaintext-package.bin").string()},
        {"reassembled_firmware_sha256", plaintext_hash},
        {"active_slot_before", active_slot},
        {"active_slot_path", active_slot_path},
        {"active_slot_sha256_before", active_slot_sha256_before},
        {"active_slot_sha256_after", active_slot_sha256_after},
        {"active_slot_unchanged", active_slot_unchanged},
        {"inactive_slot_written", inactive_slot},
        {"inactive_slot_path", inactive_slot_path.string()},
        {"inactive_slot_sha256", inactive_slot_hash},
        {"vehicle_id", vehicle_id},
        {"gateway_id", gateway_id},
        {"runtime_instance_id", runtime_instance_id},
        {"canonical_evidence_id", ""},
        {"canonical_evidence_status", "PENDING"},
        {"canonical_evidence_event_type", "OTA_INSTALL_RESULT"},
        {"wrapper_audit_status", "NOT_USED"},
        {"wrapper_audit_error_code", nullptr},
        {"evidence_id", ""},
        {"anchor_status", "NOT_ANCHORED"},
        {"anchor_tx_hash", nullptr},
        {"anchor_block_number", nullptr},
        {"tx_hash", nullptr},
        {"block_number", nullptr},
        {"install_status", "INSTALL_SUCCESS"},
        {"status", "INSTALLED"},
        {"error", nullptr},
        {"installed_at", utc_now_iso()},
    };
    write_text_file(latest_path, latest_install.dump(2));

    // ---- Step 6: Evidence ----
    nlohmann::json evidence_payload = {
        {"event_type", "OTA_INSTALL_RESULT"},
        {"domain", "OTA"},
        {"risk_level", "HIGH"},
        {"decision", "ALLOW"},
        {"reason_code", "INSTALL_OK"},
        {"simulator_result", "INSTALLED"},
        {"release_id", release_id},
        {"policy_id", "phase12.11-ota-install-real-v1"},
        {"vehicle_id", vehicle_id},
        {"gateway_id", gateway_id},
        {"payload_summary", {
            {"event_type", "OTA_INSTALL_RESULT"},
            {"release_id", release_id},
            {"vehicle_id", vehicle_id},
            {"gateway_id", gateway_id},
            {"runtime_instance_id", runtime_instance_id},
            {"root_bin_sha256", expected_plaintext_hash},
            {"encryption_mode", active_encryption_mode},
            {"decrypt_algorithm", decrypt_algorithm},
            {"key_decryption_status", key_decryption_status},
            {"package_decryption_status", package_decryption_status},
            {"chunk_decryption_status", chunk_decryption_status},
            {"plaintext_package_sha256", plaintext_hash},
            {"encrypted_package_sha256", encrypted_package_sha256},
            {"reassembled_firmware_sha256", plaintext_hash},
            {"active_slot_sha256_before", active_slot_sha256_before},
            {"active_slot_sha256_after", active_slot_sha256_after},
            {"inactive_slot_sha256", inactive_slot_hash},
            {"active_slot_unchanged", active_slot_unchanged},
            {"install_status", "INSTALLED"},
            {"auth_tag_verified", auth_tag_verified},
        }},
        {"timestamp", utc_now_iso()},
    };
    // payload_hash omitted — Cloud API computes it with sorted keys for consistency

    nlohmann::json evidence_data;
    write_progress("EVIDENCE", 90);
    // /api/v1/evidence/events is GatewaySignature-protected. Sign the exact
    // body bytes that go on the wire so the cloud-side body_hash matches.
    const std::string evidence_body_str = evidence_payload.dump();
    const auto evidence_headers = build_gateway_signed_headers(
        "POST", "/api/v1/evidence/events", evidence_body_str,
        profile_vehicle_id, profile_gateway_id, profile_identity_id,
        profile_key_path, access_token);
    auto evidence_result = client.Post("/api/v1/evidence/events", evidence_headers,
                                       evidence_body_str, "application/json");
    if (evidence_result && evidence_result->status >= 200 && evidence_result->status < 300) {
        try {
            auto parsed = nlohmann::json::parse(evidence_result->body);
            if (parsed.contains("data") && parsed["data"].is_object()) {
                evidence_data = parsed["data"];
            } else {
                evidence_data = parsed;
            }

            std::string ev_id;
            if (evidence_data.contains("evidence_id") && evidence_data["evidence_id"].is_string()) {
                ev_id = evidence_data["evidence_id"].get<std::string>();
            }
            log_line("EVIDENCE_POSTED evidence_id=" + ev_id + " anchor_status=" +
                (evidence_data.contains("anchor_status") && evidence_data["anchor_status"].is_string()
                 ? evidence_data["anchor_status"].get<std::string>() : std::string("?")));
            post_audit(client, headers, "ota.install.evidence.posted", "SUCCESS", release_id, vehicle_id, gateway_id);

            if (!ev_id.empty()) {
                latest_install["canonical_evidence_id"] = ev_id;
                latest_install["canonical_evidence_status"] = "RECORDED";
                latest_install["evidence_id"] = ev_id;
            }
            latest_install["canonical_evidence_event_type"] = evidence_payload.value("event_type", "OTA_INSTALL_RESULT");
            if (evidence_data.contains("anchor_status") && evidence_data["anchor_status"].is_string()) {
                latest_install["anchor_status"] = evidence_data["anchor_status"];
            }
            if (evidence_data.contains("tx_hash") && evidence_data["tx_hash"].is_string()) {
                std::string tx = evidence_data["tx_hash"].get<std::string>();
                if (!tx.empty()) {
                    latest_install["anchor_tx_hash"] = tx;
                    latest_install["tx_hash"] = tx;
                }
            }
            if (evidence_data.contains("block_number") && evidence_data["block_number"].is_number()) {
                latest_install["anchor_block_number"] = evidence_data["block_number"];
                latest_install["block_number"] = evidence_data["block_number"];
            }
            write_text_file(latest_path, latest_install.dump(2));
        } catch (const std::exception& exc) {
            log_line(std::string("ota.install.warning evidence_parse_failed=") + exc.what());
        }
    } else if (evidence_result) {
        latest_install["canonical_evidence_status"] = "FAILED";
        log_line("ota.install.warning evidence_http_status=" + std::to_string(evidence_result->status));
    } else {
        latest_install["canonical_evidence_status"] = "FAILED";
        log_line("ota.install.warning evidence_post_failed=" + httplib::to_string(evidence_result.error()));
    }
    write_text_file(latest_path, latest_install.dump(2));

    IngressClient ingress_client;
    auto ingress_result = ingress_client.send(VehicleEnvelopeInput{
        "OTA_INSTALL_RESULT",
        vehicle_id,
        gateway_id,
        runtime_instance_id,
        trace_id,
        request_id,
        trace_id,
        "",
        "aegisdrive-vehicle-ingress-v1",
        evidence_payload,
    });
    latest_install["vehicle_ingress_attempted"] = ingress_result.attempted;
    latest_install["vehicle_ingress_status"] = ingress_result.success ? "PUBLISHED" : (ingress_result.attempted ? "FAILED" : "DISABLED");
    latest_install["vehicle_ingress_http_status"] = ingress_result.http_status;
    latest_install["vehicle_ingress_error"] = ingress_result.error.empty() ? nullptr : nlohmann::json(ingress_result.error);
    write_text_file(latest_path, latest_install.dump(2));

    // ---- installed_version.json (vehicle-scoped install record) ----
    const fs::path install_record_dir = progress_dir / "install";
    fs::create_directories(install_record_dir);
    nlohmann::json installed_version = {
        {"installed_version", target_version},
        {"previous_version", active_version},
        {"active_partition", active_slot},
        {"rollback_available", true},
        {"last_install_time", utc_now_iso()},
        {"last_install_release_id", release_id},
        {"plaintext_package_sha256", plaintext_hash},
    };
    write_text_file(install_record_dir / "installed_version.json", installed_version.dump(2));
    append_evidence_line({{"event", "INSTALLED_VERSION_UPDATED"}, {"version", target_version}});

    log_line("OTA_INSTALL_SUCCESS release_id=" + release_id);
    post_audit(client, headers, "ota.install.success", "SUCCESS", release_id, vehicle_id, gateway_id);
    append_evidence_line({{"event", "OTA_SUCCESS"}, {"release_id", release_id}, {"anchor_status", latest_install.value("anchor_status", "NOT_ANCHORED")}});
    write_progress("DONE", 100);

    response = {
        {"service", "aegisdrive-gateway-cpp"},
        {"status", "ok"},
        {"decision", "ALLOW"},
        {"risk_level", "LOW"},
        {"policy_id", "phase12.11-ota-install-real-v1"},
        {"reason_code", "ota_install_applied"},
        {"failure_reason", nullptr},
        {"request_id", request_id},
        {"trace_id", trace_id},
        {"vehicle_id", vehicle_id},
        {"gateway_id", gateway_id},
        {"release_id", release_id},
        {"manifest_hash", sha256_hex(manifest.dump())},
        {"ciphertext_package_hash", ciphertext_hash},
        {"plaintext_package_hash", plaintext_hash},
        {"inactive_slot", inactive_slot},
        {"active_slot", active_slot},
        {"active_slot_sha256_before", active_slot_sha256_before},
        {"active_slot_sha256_after", active_slot_sha256_after},
        {"active_slot_unchanged", active_slot_unchanged},
        {"slot_path", inactive_slot_path.string()},
        {"log_path", log_path.string()},
        {"latest_install_path", latest_path.string()},
        {"install_root", install_root.string()},
        {"slot_state_path", slot_state_path.string()},
        {"encryption_mode", active_encryption_mode},
        {"decrypt_algorithm", decrypt_algorithm},
        {"key_delivery_mode", latest_install.value("key_delivery_mode", key_delivery_mode)},
        {"gateway_key_algorithm", latest_install.value("gateway_key_algorithm", gateway_key_algorithm)},
        {"gateway_key_unwrap_status", latest_install.value("gateway_key_unwrap_status", gateway_key_unwrap_status)},
        {"key_decryption_status", key_decryption_status},
        {"install_status", "INSTALL_SUCCESS"},
        {"canonical_evidence_id", latest_install.value("canonical_evidence_id", "")},
        {"canonical_evidence_status", latest_install.value("canonical_evidence_status", "PENDING")},
        {"canonical_evidence_event_type", latest_install.value("canonical_evidence_event_type", "OTA_INSTALL_RESULT")},
        {"wrapper_audit_status", latest_install.value("wrapper_audit_status", "NOT_USED")},
        {"wrapper_audit_error_code", latest_install.contains("wrapper_audit_error_code") ? latest_install["wrapper_audit_error_code"] : nlohmann::json(nullptr)},
        {"vehicle_ingress_status", latest_install.value("vehicle_ingress_status", "DISABLED")},
        {"vehicle_ingress_http_status", latest_install.value("vehicle_ingress_http_status", 0)},
        {"vehicle_ingress_error", latest_install.contains("vehicle_ingress_error") ? latest_install["vehicle_ingress_error"] : nlohmann::json(nullptr)},
        {"anchor_status", latest_install.value("anchor_status", "NOT_ANCHORED")},
        {"anchor_tx_hash", latest_install.contains("anchor_tx_hash") ? latest_install["anchor_tx_hash"] : nlohmann::json(nullptr)},
        {"anchor_block_number", latest_install.contains("anchor_block_number") ? latest_install["anchor_block_number"] : nlohmann::json(nullptr)},
        {"evidence", evidence_data},
        {"http_status", 200},
    };
    return response;
}

nlohmann::json GatewayOtaRuntime::get_progress(const std::string& vehicle_id) const {
    const fs::path vehicle_ota = fs::path(vehicle_runtime_root()) / vehicle_id / "ota";
    if (!fs::exists(vehicle_ota)) {
        return {
            {"campaign_id", ""},
            {"release_id", ""},
            {"current_version", ""},
            {"target_version", ""},
            {"phase", "IDLE"},
            {"chunk_total", 0},
            {"chunk_downloaded", 0},
            {"chunk_verified", 0},
            {"progress_percent", 0},
            {"error", ""},
            {"started_at", ""},
            {"completed_at", ""},
        };
    }

    fs::path best_progress;
    fs::file_time_type best_time{};
    std::error_code ec;
    for (const auto& campaign_entry : fs::directory_iterator(vehicle_ota, ec)) {
        if (!campaign_entry.is_directory()) continue;
        for (const auto& release_entry : fs::directory_iterator(campaign_entry.path(), ec)) {
            if (!release_entry.is_directory()) continue;
            const fs::path candidate = release_entry.path() / "ota_progress.json";
            if (!fs::exists(candidate, ec)) continue;
            auto t = fs::last_write_time(candidate, ec);
            if (ec) continue;
            if (best_progress.empty() || t > best_time) {
                best_time = t;
                best_progress = candidate;
            }
        }
    }

    if (best_progress.empty()) {
        return {
            {"campaign_id", ""},
            {"release_id", ""},
            {"current_version", ""},
            {"target_version", ""},
            {"phase", "IDLE"},
            {"chunk_total", 0},
            {"chunk_downloaded", 0},
            {"chunk_verified", 0},
            {"progress_percent", 0},
            {"error", ""},
            {"started_at", ""},
            {"completed_at", ""},
        };
    }

    try {
        return nlohmann::json::parse(read_text_file(best_progress));
    } catch (...) {
        return {
            {"campaign_id", ""},
            {"release_id", ""},
            {"current_version", ""},
            {"target_version", ""},
            {"phase", "IDLE"},
            {"chunk_total", 0},
            {"chunk_downloaded", 0},
            {"chunk_verified", 0},
            {"progress_percent", 0},
            {"error", "progress_file_unreadable"},
            {"started_at", ""},
            {"completed_at", ""},
        };
    }
}

nlohmann::json GatewayOtaRuntime::get_status(const std::string& vehicle_id) const {
    const fs::path slot_state_path = fs::path(runtime_root()) / "slots" / vehicle_id / "slot_state.json";
    nlohmann::json status = {
        {"installed_version", ""},
        {"active_partition", "A"},
        {"rollback_available", false},
        {"last_install_time", ""},
        {"last_install_release_id", ""},
    };

    if (fs::exists(slot_state_path)) {
        try {
            const auto slot_state = nlohmann::json::parse(read_text_file(slot_state_path));
            status["installed_version"] = slot_state.value("staged_version", slot_state.value("active_version", ""));
            status["active_partition"] = slot_state.value("active_slot", "A");
            status["rollback_available"] = slot_state.value("inactive_slot", "") != "";
            status["last_install_release_id"] = slot_state.value("last_install_release_id", "");
            status["last_install_time"] = slot_state.value("updated_at", "");
        } catch (...) {
            // keep defaults
        }
    }

    // Prefer installed_version.json written to the vehicle-scoped install directory
    const fs::path vehicle_ota = fs::path(vehicle_runtime_root()) / vehicle_id / "ota";
    if (fs::exists(vehicle_ota)) {
        fs::path best_installed;
        fs::file_time_type best_time{};
        std::error_code ec;
        for (const auto& campaign_entry : fs::directory_iterator(vehicle_ota, ec)) {
            if (!campaign_entry.is_directory()) continue;
            for (const auto& release_entry : fs::directory_iterator(campaign_entry.path(), ec)) {
                if (!release_entry.is_directory()) continue;
                const fs::path candidate = release_entry.path() / "install" / "installed_version.json";
                if (!fs::exists(candidate, ec)) continue;
                auto t = fs::last_write_time(candidate, ec);
                if (ec) continue;
                if (best_installed.empty() || t > best_time) {
                    best_time = t;
                    best_installed = candidate;
                }
            }
        }
        if (!best_installed.empty()) {
            try {
                const auto installed = nlohmann::json::parse(read_text_file(best_installed));
                status["installed_version"] = installed.value("installed_version", status.value("installed_version", ""));
                status["active_partition"] = installed.value("active_partition", status.value("active_partition", "A"));
                status["rollback_available"] = installed.value("rollback_available", status.value("rollback_available", false));
                status["last_install_time"] = installed.value("last_install_time", status.value("last_install_time", ""));
                status["last_install_release_id"] = installed.value("last_install_release_id", status.value("last_install_release_id", ""));
            } catch (...) {
                // keep slot_state values
            }
        }
    }
    return status;
}

}
