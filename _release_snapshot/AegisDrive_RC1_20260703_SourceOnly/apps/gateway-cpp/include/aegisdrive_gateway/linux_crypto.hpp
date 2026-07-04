// linux_crypto.hpp — OpenSSL-backed implementations of the P-256 / AES-GCM
// crypto primitives required by the AegisDrive C++ Gateway on Linux.
//
// On Windows, the Gateway uses BCrypt (bcrypt.h) for ECDSA-P256 keygen,
// ECDSA-P256 signing, ECDH-P256 key agreement, and AES-256-GCM decryption.
// On Linux, those same operations are implemented here via OpenSSL EVP APIs
// so the Docker build (ubuntu:24.04 + libssl-dev) produces a fully functional
// gateway that can enroll, sign requests, pull manifests, download chunks,
// unwrap key grants, decrypt packages, and write real runtime artifacts.
//
// This header is the single entry point for all Linux crypto; the .cpp files
// call these functions from their `#else` (non-_WIN32) branches.
#pragma once

#include <openssl/evp.h>
#include <openssl/ec.h>
#include <openssl/pem.h>
#include <openssl/rand.h>
#include <openssl/err.h>

#include <cstdint>
#include <cstring>
#include <stdexcept>
#include <string>
#include <vector>

namespace aegisdrive {
namespace linux_crypto {

// Generate an ECDSA-P256 / ECDH-P256 keypair and return the JSON key file
// content (same format as the Windows BCrypt path):
//   { "kty":"EC", "crv":"P-256", "alg":"ECDH_P256",
//     "x_b64":..., "y_b64":..., "d_b64":..., "public_key":"AEGIS-ECDH-P256:..." }
//
// The public_key field uses the AEGIS-ECDH-P256 SEC1 base64 format so the
// cloud-side fingerprint calculation (SHA256 of "AEGIS-ECDH-P256:" + b64)
// matches byte-for-byte.
//
// Throws std::runtime_error on any OpenSSL failure.
std::string generate_p256_keypair_json();

// Sign signing_base with ECDSA-P256 / SHA-256 using the private key in
// key_json (d_b64 / x_b64 / y_b64). Returns the ASN.1 DER-encoded signature
// as a hex string (same format as Windows BCryptSignHash + i2d_ECDSA_SIG).
// Returns empty string on failure.
std::string sign_ecdsa_p256_sha256(const std::string& key_json_str,
                                   const std::string& signing_base);

// Generate 16 cryptographically random bytes and return as a 32-char hex
// string. Falls back to time-based seeding if RAND_bytes fails.
std::string generate_random_nonce_hex();

// ECDH-P256 key agreement: compute the shared secret X-coordinate (32 bytes,
// big-endian SEC1) between the gateway's private key (d_b64/x_b64/y_b64 in
// key_json_str) and the peer's ephemeral public key (65-byte SEC1 uncompressed:
// 0x04 || X || Y). Returns the 32-byte shared X coordinate, or empty vector
// on failure.
std::vector<unsigned char> ecdh_p256_shared_secret(
    const std::string& key_json_str,
    const std::vector<unsigned char>& peer_pub_sec1);

// AES-256-GCM decryption. Returns plaintext on success; sets error on failure.
// key must be 32 bytes, iv 12 bytes, auth_tag 16 bytes.
struct AesGcmResult {
  bool success = false;
  bool auth_tag_verified = false;
  std::string plaintext;
  std::string error;
};
AesGcmResult decrypt_aes_256_gcm(const std::string& ciphertext,
                                 const std::vector<unsigned char>& key,
                                 const std::vector<unsigned char>& iv,
                                 const std::vector<unsigned char>& auth_tag);

// Base64 helpers (matching the Windows path's base64_encode_profile /
// base64_decode_profile). These are declared here so the Linux crypto paths
// don't depend on platform-specific base64 helpers.
std::string base64_encode(const std::vector<unsigned char>& bytes);
std::vector<unsigned char> base64_decode(const std::string& encoded);

}  // namespace linux_crypto
}  // namespace aegisdrive
