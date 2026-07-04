#pragma once

// gateway_signing.hpp provides a platform-agnostic ECDSA-P256-SHA256 signing
// primitive used by both the GatewayIdentityManager (enrollment proof) and the
// OTA runtime (signed cloud-api requests for manifest/chunks/key-grant).
//
// On Windows the signing is performed via BCrypt; on Linux it delegates to
// linux_crypto (OpenSSL). Both paths return the ASN.1 DER-encoded (r, s) pair
// as a lowercase hex string, matching the format expected by the Cloud API's
// GatewaySignature middleware.

#include <string>

#include "../third_party/json.hpp"

namespace aegisdrive {
namespace signing {

// sign_ecdsa_p256_sha256 signs the SHA-256 digest of signing_base using the
// P-256 private key described by key_json (fields: d_b64, x_b64, y_b64).
// Returns the DER-encoded signature as lowercase hex, or an empty string on
// any failure (missing key fields, BCrypt/OpenSSL error).
std::string sign_ecdsa_p256_sha256(const nlohmann::json& key_json,
                                   const std::string& signing_base);

}  // namespace signing
}  // namespace aegisdrive
