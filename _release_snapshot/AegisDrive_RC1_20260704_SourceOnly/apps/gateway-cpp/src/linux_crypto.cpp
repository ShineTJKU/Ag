// linux_crypto.cpp — OpenSSL implementations of the AegisDrive Gateway crypto
// primitives for Linux. See linux_crypto.hpp for the full contract.
#include "aegisdrive_gateway/linux_crypto.hpp"

#include <openssl/bio.h>
#include <openssl/buffer.h>
#include <openssl/obj_mac.h>

#include <chrono>
#include "../third_party/json.hpp"

namespace aegisdrive {
namespace linux_crypto {

namespace {

// ---- base64 (no external dependency) ----

std::string b64_encode_raw(const unsigned char* data, std::size_t len) {
    BIO* b64 = BIO_new(BIO_f_base64());
    BIO* mem = BIO_new(BIO_s_mem());
    b64 = BIO_push(b64, mem);
    BIO_set_flags(b64, BIO_FLAGS_BASE64_NO_NL);
    BIO_write(b64, data, static_cast<int>(len));
    BIO_flush(b64);
    BUF_MEM* buf_ptr = nullptr;
    BIO_get_mem_ptr(b64, &buf_ptr);
    std::string out(buf_ptr->data, buf_ptr->length);
    BIO_free_all(b64);
    return out;
}

std::vector<unsigned char> b64_decode_raw(const std::string& encoded) {
    BIO* b64 = BIO_new(BIO_f_base64());
    BIO* mem = BIO_new_mem_buf(encoded.data(), static_cast<int>(encoded.size()));
    b64 = BIO_push(b64, mem);
    BIO_set_flags(b64, BIO_FLAGS_BASE64_NO_NL);
    std::vector<unsigned char> out(encoded.size());
    int n = BIO_read(b64, out.data(), static_cast<int>(out.size()));
    BIO_free_all(b64);
    if (n <= 0) return {};
    out.resize(static_cast<std::size_t>(n));
    return out;
}

}  // namespace

std::string base64_encode(const std::vector<unsigned char>& bytes) {
    return b64_encode_raw(bytes.data(), bytes.size());
}

std::vector<unsigned char> base64_decode(const std::string& encoded) {
    return b64_decode_raw(encoded);
}

// ---- P-256 keypair generation ----

std::string generate_p256_keypair_json() {
    EVP_PKEY* pkey = nullptr;
    EVP_PKEY_CTX* pctx = EVP_PKEY_CTX_new_id(EVP_PKEY_EC, nullptr);
    if (!pctx) throw std::runtime_error("EVP_PKEY_CTX_new_id failed");
    if (EVP_PKEY_keygen_init(pctx) <= 0) {
        EVP_PKEY_CTX_free(pctx);
        throw std::runtime_error("EVP_PKEY_keygen_init failed");
    }
    if (EVP_PKEY_CTX_set_ec_paramgen_curve_nid(pctx, NID_X9_62_prime256v1) <= 0) {
        EVP_PKEY_CTX_free(pctx);
        throw std::runtime_error("set P-256 curve failed");
    }
    if (EVP_PKEY_keygen(pctx, &pkey) <= 0) {
        EVP_PKEY_CTX_free(pctx);
        throw std::runtime_error("EVP_PKEY_keygen failed");
    }
    EVP_PKEY_CTX_free(pctx);

    // Extract raw X, Y, D via EC_KEY (P-256 → 32 bytes each).
    EC_KEY* ec = EVP_PKEY_get1_EC_KEY(pkey);
    EVP_PKEY_free(pkey);
    if (!ec) throw std::runtime_error("EVP_PKEY_get1_EC_KEY failed");
    const EC_POINT* pub = EC_KEY_get0_public_key(ec);
    const EC_GROUP* group = EC_KEY_get0_group(ec);
    const BIGNUM* d = EC_KEY_get0_private_key(ec);
    if (!pub || !group || !d) {
        EC_KEY_free(ec);
        throw std::runtime_error("EC_KEY missing pub/group/d");
    }
    BIGNUM* x = BN_new();
    BIGNUM* y = BN_new();
    if (!EC_POINT_get_affine_coordinates_GFp(group, pub, x, y, nullptr)) {
        BN_free(x);
        BN_free(y);
        EC_KEY_free(ec);
        throw std::runtime_error("EC_POINT_get_affine_coordinates failed");
    }

    std::vector<unsigned char> x_bytes(32, 0), y_bytes(32, 0), d_bytes(32, 0);
    BN_bn2binpad(x, x_bytes.data(), 32);
    BN_bn2binpad(y, y_bytes.data(), 32);
    BN_bn2binpad(d, d_bytes.data(), 32);
    BN_free(x);
    BN_free(y);
    EC_KEY_free(ec);

    // Build SEC1 uncompressed public key: 0x04 || X || Y
    std::vector<unsigned char> sec1;
    sec1.reserve(65);
    sec1.push_back(0x04);
    sec1.insert(sec1.end(), x_bytes.begin(), x_bytes.end());
    sec1.insert(sec1.end(), y_bytes.begin(), y_bytes.end());
    const std::string public_key = "AEGIS-ECDH-P256:" + b64_encode_raw(sec1.data(), sec1.size());

    nlohmann::json key_json = {
        {"kty", "EC"},
        {"crv", "P-256"},
        {"alg", "ECDH_P256"},
        {"x_b64", b64_encode_raw(x_bytes.data(), 32)},
        {"y_b64", b64_encode_raw(y_bytes.data(), 32)},
        {"d_b64", b64_encode_raw(d_bytes.data(), 32)},
        {"public_key", public_key},
    };
    return key_json.dump(2);
}

// ---- ECDSA-P256 / SHA-256 signing ----

std::string sign_ecdsa_p256_sha256(const std::string& key_json_str,
                                   const std::string& signing_base) {
    nlohmann::json key_json;
    try {
        key_json = nlohmann::json::parse(key_json_str);
    } catch (...) {
        return {};
    }
    if (!key_json.contains("d_b64") || !key_json.contains("x_b64") || !key_json.contains("y_b64")) {
        return {};
    }
    auto d_bytes = b64_decode_raw(key_json.value("d_b64", ""));
    auto x_bytes = b64_decode_raw(key_json.value("x_b64", ""));
    auto y_bytes = b64_decode_raw(key_json.value("y_b64", ""));
    if (d_bytes.size() != 32 || x_bytes.size() != 32 || y_bytes.size() != 32) {
        return {};
    }

    // Build EC_KEY from raw components.
    EC_KEY* ec = EC_KEY_new_by_curve_name(NID_X9_62_prime256v1);
    if (!ec) return {};
    BIGNUM* x_bn = BN_bin2bn(x_bytes.data(), 32, nullptr);
    BIGNUM* y_bn = BN_bin2bn(y_bytes.data(), 32, nullptr);
    BIGNUM* d_bn = BN_bin2bn(d_bytes.data(), 32, nullptr);
    EC_GROUP* group = EC_GROUP_new_by_curve_name(NID_X9_62_prime256v1);
    EC_POINT* pub_point = EC_POINT_new(group);
    bool ok = EC_POINT_set_affine_coordinates_GFp(group, pub_point, x_bn, y_bn, nullptr) == 1;
    ok = ok && EC_KEY_set_public_key(ec, pub_point) == 1;
    ok = ok && EC_KEY_set_private_key(ec, d_bn) == 1;
    BN_free(x_bn);
    BN_free(y_bn);
    BN_free(d_bn);
    EC_POINT_free(pub_point);
    EC_GROUP_free(group);
    if (!ok) {
        EC_KEY_free(ec);
        return {};
    }

    // SHA-256 digest of signing_base.
    unsigned char digest[32];
    EVP_MD_CTX* mdctx = EVP_MD_CTX_new();
    EVP_DigestInit_ex(mdctx, EVP_sha256(), nullptr);
    EVP_DigestUpdate(mdctx, signing_base.data(), signing_base.size());
    unsigned int digest_len = 0;
    EVP_DigestFinal_ex(mdctx, digest, &digest_len);
    EVP_MD_CTX_free(mdctx);

    // ECDSA sign → ASN.1 DER.
    ECDSA_SIG* sig = ECDSA_do_sign(digest, 32, ec);
    EC_KEY_free(ec);
    if (!sig) return {};

    unsigned char* der_buf = nullptr;
    int der_len = i2d_ECDSA_SIG(sig, &der_buf);
    ECDSA_SIG_free(sig);
    if (der_len <= 0) return {};

    // Hex-encode the DER signature.
    std::string hex;
    hex.reserve(static_cast<std::size_t>(der_len) * 2);
    static const char hex_chars[] = "0123456789abcdef";
    for (int i = 0; i < der_len; ++i) {
        hex.push_back(hex_chars[(der_buf[i] >> 4) & 0x0F]);
        hex.push_back(hex_chars[der_buf[i] & 0x0F]);
    }
    OPENSSL_free(der_buf);
    return hex;
}

// ---- random nonce ----

std::string generate_random_nonce_hex() {
    unsigned char buf[16] = {0};
    if (RAND_bytes(buf, sizeof(buf)) != 1) {
        // Fallback (not cryptographically strong).
        const auto now = std::chrono::system_clock::now().time_since_epoch().count();
        for (std::size_t i = 0; i < sizeof(buf); ++i) {
            buf[i] = static_cast<unsigned char>((now >> (i * 8)) & 0xFF);
        }
    }
    std::string hex;
    hex.reserve(32);
    static const char hex_chars[] = "0123456789abcdef";
    for (unsigned char b : buf) {
        hex.push_back(hex_chars[(b >> 4) & 0x0F]);
        hex.push_back(hex_chars[b & 0x0F]);
    }
    return hex;
}

// ---- ECDH-P256 shared secret ----

std::vector<unsigned char> ecdh_p256_shared_secret(
    const std::string& key_json_str,
    const std::vector<unsigned char>& peer_pub_sec1) {
    if (peer_pub_sec1.size() != 65 || peer_pub_sec1[0] != 0x04) return {};

    nlohmann::json key_json;
    try {
        key_json = nlohmann::json::parse(key_json_str);
    } catch (...) {
        return {};
    }
    auto d_bytes = b64_decode_raw(key_json.value("d_b64", ""));
    auto x_bytes = b64_decode_raw(key_json.value("x_b64", ""));
    auto y_bytes = b64_decode_raw(key_json.value("y_b64", ""));
    if (d_bytes.size() != 32 || x_bytes.size() != 32 || y_bytes.size() != 32) return {};

    // Build gateway private EC_KEY.
    EC_KEY* priv_ec = EC_KEY_new_by_curve_name(NID_X9_62_prime256v1);
    if (!priv_ec) return {};
    BIGNUM* x_bn = BN_bin2bn(x_bytes.data(), 32, nullptr);
    BIGNUM* y_bn = BN_bin2bn(y_bytes.data(), 32, nullptr);
    BIGNUM* d_bn = BN_bin2bn(d_bytes.data(), 32, nullptr);
    EC_GROUP* group = EC_GROUP_new_by_curve_name(NID_X9_62_prime256v1);
    EC_POINT* pub_point = EC_POINT_new(group);
    bool ok = EC_POINT_set_affine_coordinates_GFp(group, pub_point, x_bn, y_bn, nullptr) == 1;
    ok = ok && EC_KEY_set_public_key(priv_ec, pub_point) == 1;
    ok = ok && EC_KEY_set_private_key(priv_ec, d_bn) == 1;
    BN_free(x_bn);
    BN_free(y_bn);
    BN_free(d_bn);
    EC_POINT_free(pub_point);
    EC_GROUP_free(group);
    if (!ok) {
        EC_KEY_free(priv_ec);
        return {};
    }

    // Parse the peer's SEC1 uncompressed public key directly into an EC_POINT.
    // (OpenSSL 3.0 removed d2i_EC_KEY; EC_POINT_oct2point is the non-deprecated
    // path for parsing a raw SEC1 0x04||X||Y point.)
    EC_GROUP* peer_group = EC_GROUP_new_by_curve_name(NID_X9_62_prime256v1);
    EC_POINT* peer_point = EC_POINT_new(peer_group);
    bool peer_ok = peer_point && peer_group &&
                   EC_POINT_oct2point(peer_group, peer_point, peer_pub_sec1.data(),
                                      peer_pub_sec1.size(), nullptr) == 1;
    if (!peer_ok) {
        if (peer_point) EC_POINT_free(peer_point);
        if (peer_group) EC_GROUP_free(peer_group);
        EC_KEY_free(priv_ec);
        return {};
    }

    // ECDH compute shared secret (X coordinate, 32 bytes big-endian SEC1).
    std::vector<unsigned char> secret(32, 0);
    int field_len = ECDH_compute_key(secret.data(), 32, peer_point, priv_ec, nullptr);
    EC_POINT_free(peer_point);
    EC_GROUP_free(peer_group);
    EC_KEY_free(priv_ec);
    if (field_len <= 0) return {};
    secret.resize(static_cast<std::size_t>(field_len));
    return secret;
}

// ---- AES-256-GCM decryption ----

AesGcmResult decrypt_aes_256_gcm(const std::string& ciphertext,
                                 const std::vector<unsigned char>& key,
                                 const std::vector<unsigned char>& iv,
                                 const std::vector<unsigned char>& auth_tag) {
    AesGcmResult result;
    result.success = false;
    result.auth_tag_verified = false;

    if (key.size() != 32) {
        result.error = "AES-256-GCM requires 32-byte key, got " + std::to_string(key.size());
        return result;
    }
    if (iv.size() != 12) {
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

    EVP_CIPHER_CTX* ctx = EVP_CIPHER_CTX_new();
    if (!ctx) {
        result.error = "EVP_CIPHER_CTX_new failed";
        return result;
    }

    if (EVP_DecryptInit_ex(ctx, EVP_aes_256_gcm(), nullptr, nullptr, nullptr) != 1) {
        EVP_CIPHER_CTX_free(ctx);
        result.error = "EVP_DecryptInit_ex(aes_256_gcm) failed";
        return result;
    }
    if (EVP_CIPHER_CTX_ctrl(ctx, EVP_CTRL_GCM_SET_IVLEN, 12, nullptr) != 1) {
        EVP_CIPHER_CTX_free(ctx);
        result.error = "EVP_CTRL_GCM_SET_IVLEN failed";
        return result;
    }
    if (EVP_DecryptInit_ex(ctx, nullptr, nullptr, key.data(), iv.data()) != 1) {
        EVP_CIPHER_CTX_free(ctx);
        result.error = "EVP_DecryptInit_ex(key,iv) failed";
        return result;
    }

    std::vector<unsigned char> plaintext(ciphertext.size());
    int len = 0;
    int total = 0;
    if (EVP_DecryptUpdate(ctx, plaintext.data(), &len,
                          reinterpret_cast<const unsigned char*>(ciphertext.data()),
                          static_cast<int>(ciphertext.size())) != 1) {
        EVP_CIPHER_CTX_free(ctx);
        result.error = "EVP_DecryptUpdate failed";
        return result;
    }
    total = len;

    // Set the expected GCM auth tag before final.
    if (EVP_CIPHER_CTX_ctrl(ctx, EVP_CTRL_GCM_SET_TAG, 16,
                            const_cast<unsigned char*>(auth_tag.data())) != 1) {
        EVP_CIPHER_CTX_free(ctx);
        result.error = "EVP_CTRL_GCM_SET_TAG failed";
        return result;
    }

    if (EVP_DecryptFinal_ex(ctx, plaintext.data() + total, &len) != 1) {
        EVP_CIPHER_CTX_free(ctx);
        result.error = "AES-GCM authentication tag verification FAILED";
        result.auth_tag_verified = false;
        return result;
    }
    total += len;
    EVP_CIPHER_CTX_free(ctx);

    plaintext.resize(static_cast<std::size_t>(total));
    result.plaintext.assign(reinterpret_cast<const char*>(plaintext.data()), plaintext.size());
    result.success = true;
    result.auth_tag_verified = true;
    return result;
}

}  // namespace linux_crypto
}  // namespace aegisdrive
