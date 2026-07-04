#pragma once

#include <string>
#include <vector>
#include <optional>

namespace aegisdrive {

struct AesGcmKey {
    std::vector<unsigned char> key_bytes;   // 32 bytes for AES-256
    std::vector<unsigned char> iv;          // 12 bytes nonce/IV
    std::vector<unsigned char> auth_tag;    // 16 bytes authentication tag
    std::string algorithm;                  // "AES-256-GCM"
};

struct DecryptResult {
    std::string plaintext;
    bool success = false;
    std::string error;
    bool auth_tag_verified = false;
};

class OtaDecryptor {
public:
    OtaDecryptor() = default;

    /// Decrypt AES-256-GCM ciphertext. Returns plaintext on success.
    /// On auth tag failure, returns empty string with auth_tag_verified=false.
    DecryptResult decrypt_aes_gcm(
        const std::string& ciphertext,
        const std::vector<unsigned char>& key,
        const std::vector<unsigned char>& iv,
        const std::vector<unsigned char>& auth_tag) const;

    /// Decrypt XOR (legacy, for backward compatibility testing only).
    /// Returns the XOR result of data with repeating key.
    static std::string decrypt_xor(const std::string& data, const std::string& key);

    /// Check if AES-GCM is available on this platform.
    static bool is_aes_gcm_available();

private:
#ifdef _WIN32
    DecryptResult decrypt_aes_gcm_bcrypt(
        const std::string& ciphertext,
        const std::vector<unsigned char>& key,
        const std::vector<unsigned char>& iv,
        const std::vector<unsigned char>& auth_tag) const;
#endif
};

}  // namespace aegisdrive
