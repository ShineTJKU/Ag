#include "aegisdrive_gateway/gateway_signing.hpp"

#include <fstream>
#include <string>
#include <vector>

#include "aegisdrive_gateway/hash_utils.hpp"

#ifdef _WIN32
#include <windows.h>
#include <bcrypt.h>
#pragma comment(lib, "bcrypt.lib")
#else
#include "aegisdrive_gateway/linux_crypto.hpp"
#endif

namespace aegisdrive {
namespace signing {

namespace {

// Base64 decode for the JWK key fields (d_b64, x_b64, y_b64). Standard
// base64 with padding; matches the encoding used by generate_gateway_keypair_json.
const std::string base64_chars =
    "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    "abcdefghijklmnopqrstuvwxyz"
    "0123456789+/";

std::vector<unsigned char> base64_decode(const std::string& encoded) {
    std::vector<unsigned char> result;
    std::vector<int> table(256, -1);
    for (int i = 0; i < 64; ++i) table[static_cast<unsigned char>(base64_chars[i])] = i;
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

std::string hex_encode(const std::vector<unsigned char>& bytes) {
    static const char hex_chars[] = "0123456789abcdef";
    std::string out;
    out.reserve(bytes.size() * 2);
    for (const auto byte : bytes) {
        out.push_back(hex_chars[(byte >> 4) & 0x0F]);
        out.push_back(hex_chars[byte & 0x0F]);
    }
    return out;
}

}  // namespace

std::string sign_ecdsa_p256_sha256(const nlohmann::json& key_json,
                                   const std::string& signing_base) {
    auto dbg = [](const std::string& msg) {
        std::ofstream dl("ota_signing_debug.log", std::ios::app);
        if (dl) dl << "[SIGN] " << msg << "\n";
    };
    if (!key_json.contains("d_b64") || !key_json.contains("x_b64") || !key_json.contains("y_b64")) {
        dbg("missing key fields");
        return {};
    }
    const auto d_bytes = base64_decode(key_json.value("d_b64", ""));
    const auto x_bytes = base64_decode(key_json.value("x_b64", ""));
    const auto y_bytes = base64_decode(key_json.value("y_b64", ""));
    dbg("decoded sizes: d=" + std::to_string(d_bytes.size()) +
        " x=" + std::to_string(x_bytes.size()) +
        " y=" + std::to_string(y_bytes.size()));
    if (d_bytes.size() != 32 || x_bytes.size() != 32 || y_bytes.size() != 32) {
        dbg("size check failed");
        return {};
    }

#ifdef _WIN32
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
    if (!BCRYPT_SUCCESS(status)) {
        dbg("BCryptOpenAlgorithmProvider failed: 0x" + std::to_string(status));
        return {};
    }
    // ECC private keys are asymmetric and must be imported with
    // BCryptImportKeyPair (not BCryptImportKey, which is for symmetric keys
    // and returns STATUS_NOT_SUPPORTED for ECC blobs).
    status = BCryptImportKeyPair(alg, nullptr, BCRYPT_ECCPRIVATE_BLOB, &key,
                                 blob.data(), static_cast<ULONG>(blob.size()), 0);
    if (!BCRYPT_SUCCESS(status)) {
        dbg("BCryptImportKeyPair failed: 0x" + std::to_string(status) +
            " blob_size=" + std::to_string(blob.size()));
        BCryptCloseAlgorithmProvider(alg, 0);
        return {};
    }

    // BCryptSignHash for ECDSA produces raw IEEE P1363 format (r || s, 64 bytes
    // for P-256). Go's ecdsa.VerifyASN1 expects ASN.1 DER, so we convert.
    std::vector<unsigned char> hash = sha256_bytes(signing_base);

    ULONG sig_size = 0;
    status = BCryptSignHash(key, nullptr, hash.data(), static_cast<ULONG>(hash.size()),
                            nullptr, 0, &sig_size, 0);
    if (!BCRYPT_SUCCESS(status)) {
        dbg("BCryptSignHash(size) failed: 0x" + std::to_string(status));
        BCryptDestroyKey(key);
        BCryptCloseAlgorithmProvider(alg, 0);
        return {};
    }
    std::vector<unsigned char> raw_sig(sig_size);
    status = BCryptSignHash(key, nullptr, hash.data(), static_cast<ULONG>(hash.size()),
                            raw_sig.data(), sig_size, &sig_size, 0);
    BCryptDestroyKey(key);
    BCryptCloseAlgorithmProvider(alg, 0);
    if (!BCRYPT_SUCCESS(status)) {
        dbg("BCryptSignHash(sign) failed: 0x" + std::to_string(status));
        return {};
    }
    raw_sig.resize(sig_size);
    dbg("raw sig_size=" + std::to_string(sig_size));

    // Convert raw (r || s) to ASN.1 DER: SEQUENCE { INTEGER r, INTEGER s }
    auto encode_integer = [](const unsigned char* val) {
        std::vector<unsigned char> out;
        out.push_back(0x02);  // INTEGER tag
        size_t i = 0;
        while (i < 31 && val[i] == 0) ++i;  // skip leading zeros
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
    if (raw_sig.size() != 64) {
        dbg("unexpected raw sig size (expected 64): " + std::to_string(raw_sig.size()));
        return {};
    }
    auto r_der = encode_integer(raw_sig.data());
    auto s_der = encode_integer(raw_sig.data() + 32);
    std::vector<unsigned char> der;
    der.push_back(0x30);  // SEQUENCE tag
    der.push_back(static_cast<unsigned char>(r_der.size() + s_der.size()));
    der.insert(der.end(), r_der.begin(), r_der.end());
    der.insert(der.end(), s_der.begin(), s_der.end());

    dbg("OK der_size=" + std::to_string(der.size()));
    return hex_encode(der);
#else
    return aegisdrive::linux_crypto::sign_ecdsa_p256_sha256(key_json.dump(), signing_base);
#endif
}

}  // namespace signing
}  // namespace aegisdrive
