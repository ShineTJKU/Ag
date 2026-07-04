#include "aegisdrive_gateway/ota_decryptor.hpp"

#include <cstring>
#include <stdexcept>
#include <string>

#ifdef _WIN32
#include <windows.h>
#include <bcrypt.h>
#pragma comment(lib, "bcrypt.lib")
#else
#include "aegisdrive_gateway/linux_crypto.hpp"
#endif

namespace aegisdrive {

// ---- XOR (legacy, for PLAINTEXT/backward compat only) ----

std::string OtaDecryptor::decrypt_xor(const std::string& data, const std::string& key) {
    if (key.empty()) {
        return data;
    }
    std::string out = data;
    for (std::size_t i = 0; i < out.size(); ++i) {
        out[i] = static_cast<char>(
            static_cast<unsigned char>(out[i]) ^
            static_cast<unsigned char>(key[i % key.size()]));
    }
    return out;
}

// ---- AES-256-GCM via Windows BCrypt ----

#ifdef _WIN32

bool OtaDecryptor::is_aes_gcm_available() {
    return true;  // BCrypt is always available on Windows
}

DecryptResult OtaDecryptor::decrypt_aes_gcm(
    const std::string& ciphertext,
    const std::vector<unsigned char>& key,
    const std::vector<unsigned char>& iv,
    const std::vector<unsigned char>& auth_tag) const
{
    return decrypt_aes_gcm_bcrypt(ciphertext, key, iv, auth_tag);
}

DecryptResult OtaDecryptor::decrypt_aes_gcm_bcrypt(
    const std::string& ciphertext,
    const std::vector<unsigned char>& key,
    const std::vector<unsigned char>& iv,
    const std::vector<unsigned char>& auth_tag) const
{
    DecryptResult result;
    result.success = false;
    result.auth_tag_verified = false;

    // Validate inputs
    if (key.size() != 32) {
        result.error = "AES-256-GCM requires 32-byte key, got " + std::to_string(key.size());
        return result;
    }
    if (iv.size() < 12) {
        result.error = "AES-256-GCM requires 12-byte IV, got " + std::to_string(iv.size());
        return result;
    }
    if (auth_tag.size() != 16) {
        result.error = "AES-256-GCM requires 16-byte auth tag, got " + std::to_string(auth_tag.size());
        return result;
    }
    if (ciphertext.empty()) {
        result.error = "Empty ciphertext";
        return result;
    }

    BCRYPT_ALG_HANDLE hAlg = nullptr;
    BCRYPT_KEY_HANDLE hKey = nullptr;
    NTSTATUS status = 0;

    // Open AES-GCM algorithm provider
    status = BCryptOpenAlgorithmProvider(&hAlg, BCRYPT_AES_ALGORITHM, nullptr, 0);
    if (!BCRYPT_SUCCESS(status)) {
        result.error = "BCryptOpenAlgorithmProvider failed: 0x" +
            std::to_string(static_cast<unsigned long>(status));
        return result;
    }

    // Set chaining mode to GCM
    status = BCryptSetProperty(hAlg, BCRYPT_CHAINING_MODE,
        (PUCHAR)BCRYPT_CHAIN_MODE_GCM,
        sizeof(BCRYPT_CHAIN_MODE_GCM), 0);
    if (!BCRYPT_SUCCESS(status)) {
        BCryptCloseAlgorithmProvider(hAlg, 0);
        result.error = "BCryptSetProperty(GCM) failed: 0x" +
            std::to_string(static_cast<unsigned long>(status));
        return result;
    }

    // Generate symmetric key from raw key bytes
    status = BCryptGenerateSymmetricKey(hAlg, &hKey, nullptr, 0,
        (PUCHAR)key.data(), static_cast<ULONG>(key.size()), 0);
    if (!BCRYPT_SUCCESS(status)) {
        BCryptCloseAlgorithmProvider(hAlg, 0);
        result.error = "BCryptGenerateSymmetricKey failed: 0x" +
            std::to_string(static_cast<unsigned long>(status));
        return result;
    }

    // Set up GCM auth info
    BCRYPT_AUTHENTICATED_CIPHER_MODE_INFO authInfo;
    BCRYPT_INIT_AUTH_MODE_INFO(authInfo);
    authInfo.pbNonce = const_cast<PUCHAR>(iv.data());
    authInfo.cbNonce = 12;
    authInfo.pbTag = const_cast<PUCHAR>(auth_tag.data());
    authInfo.cbTag = 16;

    // Allocate output buffer (same size as input for AES-GCM)
    std::vector<unsigned char> plaintext(ciphertext.size());
    ULONG cbResult = 0;

    status = BCryptDecrypt(hKey,
        (PUCHAR)ciphertext.data(),
        static_cast<ULONG>(ciphertext.size()),
        &authInfo,
        nullptr,  // no IV in pbIV for GCM (use BCRYPT_AUTHENTICATED_CIPHER_MODE_INFO)
        0,
        plaintext.data(),
        static_cast<ULONG>(plaintext.size()),
        &cbResult,
        0);

    BCryptDestroyKey(hKey);
    BCryptCloseAlgorithmProvider(hAlg, 0);

    if (status == 0xC000A002) {  // STATUS_AUTH_TAG_MISMATCH
        result.error = "AES-GCM authentication tag verification FAILED";
        result.auth_tag_verified = false;
        return result;
    }

    if (!BCRYPT_SUCCESS(status)) {
        result.error = "BCryptDecrypt failed: 0x" +
            std::to_string(static_cast<unsigned long>(status));
        return result;
    }

    result.plaintext.assign(
        reinterpret_cast<const char*>(plaintext.data()),
        static_cast<std::size_t>(cbResult));
    result.success = true;
    result.auth_tag_verified = true;
    return result;
}

#else  // non-Windows: OpenSSL AES-256-GCM

bool OtaDecryptor::is_aes_gcm_available() {
    return true;  // OpenSSL EVP_aes_256_gcm is always available on Linux
}

DecryptResult OtaDecryptor::decrypt_aes_gcm(
    const std::string& ciphertext,
    const std::vector<unsigned char>& key,
    const std::vector<unsigned char>& iv,
    const std::vector<unsigned char>& auth_tag) const
{
    auto gcm_result = aegisdrive::linux_crypto::decrypt_aes_256_gcm(ciphertext, key, iv, auth_tag);
    DecryptResult result;
    result.success = gcm_result.success;
    result.auth_tag_verified = gcm_result.auth_tag_verified;
    result.plaintext = gcm_result.plaintext;
    result.error = gcm_result.error;
    return result;
}

#endif  // _WIN32

}  // namespace aegisdrive
