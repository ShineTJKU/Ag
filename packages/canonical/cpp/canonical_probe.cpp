// AEGIS-DETERMINISTIC-CBOR-V1 canonical encoding probe (C++ reference side).
// Reproduces the pinned trust-event-vector-001 envelope digest so the C++
// implementation matches Go / Python / Solidity (V-CANON-001).
// Build:  g++ -std=c++17 -O2 -o canonical_probe canonical_probe.cpp
// Uses only the standard library; SHA-256 implemented inline (FIPS 180-4).
#include <cstdint>
#include <cstdio>
#include <cstring>
#include <string>
#include <vector>

class Sha256 {
public:
    Sha256() { init(); }
    void init() {
        m_h[0] = 0x6a09e667UL; m_h[1] = 0xbb67ae85UL; m_h[2] = 0x3c6ef372UL; m_h[3] = 0xa54ff53aUL;
        m_h[4] = 0x510e527fUL; m_h[5] = 0x9b05688cUL; m_h[6] = 0x1f83d9abUL; m_h[7] = 0x5be0cd19UL;
        m_len = 0; m_total = 0;
    }
    void update(const unsigned char* data, size_t len) {
        m_total += len;
        while (len > 0) {
            size_t space = 64 - m_len;
            size_t take = len < space ? len : space;
            std::memcpy(m_buf + m_len, data, take);
            m_len += take; data += take; len -= take;
            if (m_len == 64) { transform(m_buf); m_len = 0; }
        }
    }
    void update(const std::string& s) { update(reinterpret_cast<const unsigned char*>(s.data()), s.size()); }
    void update(const std::vector<unsigned char>& v) { update(v.data(), v.size()); }
    std::vector<unsigned char> digest() {
        uint64_t bitlen = m_total * 8;
        unsigned char pad = 0x80;
        update(&pad, 1);
        unsigned char zero = 0x00;
        while (m_len != 56) update(&zero, 1);
        unsigned char lenbytes[8];
        for (int i = 0; i < 8; i++) lenbytes[i] = static_cast<unsigned char>((bitlen >> (56 - 8 * i)) & 0xff);
        update(lenbytes, 8);
        std::vector<unsigned char> out(32);
        for (int i = 0; i < 8; i++)
            for (int j = 0; j < 4; j++)
                out[i * 4 + j] = static_cast<unsigned char>((m_h[i] >> (24 - 8 * j)) & 0xff);
        return out;
    }
private:
    static const uint32_t K[64];
    uint32_t m_h[8]; unsigned char m_buf[64]; size_t m_len = 0; uint64_t m_total = 0;
    static uint32_t rotr(uint32_t x, int n) { return (x >> n) | (x << (32 - n)); }
    void transform(const unsigned char* p) {
        uint32_t w[64];
        for (int i = 0; i < 16; i++)
            w[i] = (uint32_t(p[i*4]) << 24) | (uint32_t(p[i*4+1]) << 16) | (uint32_t(p[i*4+2]) << 8) | uint32_t(p[i*4+3]);
        for (int i = 16; i < 64; i++) {
            uint32_t s0 = rotr(w[i-15], 7) ^ rotr(w[i-15], 18) ^ (w[i-15] >> 3);
            uint32_t s1 = rotr(w[i-2], 17) ^ rotr(w[i-2], 19) ^ (w[i-2] >> 10);
            w[i] = w[i-16] + s0 + w[i-7] + s1;
        }
        uint32_t a=m_h[0], b=m_h[1], c=m_h[2], d=m_h[3], e=m_h[4], f=m_h[5], g=m_h[6], h=m_h[7];
        for (int i = 0; i < 64; i++) {
            uint32_t S1 = rotr(e, 6) ^ rotr(e, 11) ^ rotr(e, 25);
            uint32_t ch = (e & f) ^ (~e & g);
            uint32_t t1 = h + S1 + ch + K[i] + w[i];
            uint32_t S0 = rotr(a, 2) ^ rotr(a, 13) ^ rotr(a, 22);
            uint32_t maj = (a & b) ^ (a & c) ^ (b & c);
            uint32_t t2 = S0 + maj;
            h = g; g = f; f = e; e = d + t1; d = c; c = b; b = a; a = t1 + t2;
        }
        m_h[0]+=a; m_h[1]+=b; m_h[2]+=c; m_h[3]+=d; m_h[4]+=e; m_h[5]+=f; m_h[6]+=g; m_h[7]+=h;
    }
};
const uint32_t Sha256::K[64] = {
    0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,
    0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,
    0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,
    0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,
    0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,
    0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,
    0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,
    0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2 };

static std::vector<unsigned char> hex_decode(const std::string& hex) {
    std::vector<unsigned char> out;
    for (size_t i = 0; i + 1 < hex.size(); i += 2) {
        auto nib = [](char c) -> unsigned char {
            if (c >= '0' && c <= '9') return (unsigned char)(c - '0');
            if (c >= 'a' && c <= 'f') return (unsigned char)(c - 'a' + 10);
            return (unsigned char)(c - 'A' + 10);
        };
        out.push_back((unsigned char)((nib(hex[i]) << 4) | nib(hex[i + 1])));
    }
    return out;
}
static std::string to_hex(const std::vector<unsigned char>& v) {
    static const char* d = "0123456789abcdef";
    std::string s;
    for (auto b : v) { s += d[b >> 4]; s += d[b & 0xf]; }
    return s;
}
static std::vector<unsigned char> to_bytes(uint64_t v, int nbytes) {
    std::vector<unsigned char> out;
    for (int i = nbytes - 1; i >= 0; i--) out.push_back((unsigned char)((v >> (8 * i)) & 0xff));
    return out;
}

int main() {
    const char* profile = "AEGIS-DETERMINISTIC-CBOR-V1";
    const char* object_type = "TrustEvent";
    const char* domain = "AEGIS:TRUST:EVENT:v1";
    const char* canonical_hex = "a76673746174757303687365766572697479026a6576656e745f7479706571534554544c454d454e545f524553554c546d65766964656e63655f726f6f74582033333333333333333333333333333333333333333333333333333333333333336e736368656d615f76657273696f6e016e74727573745f6576656e745f6964582011111111111111111111111111111111111111111111111111111111111111117074727573745f7375626a6563745f696458202222222222222222222222222222222222222222222222222222222222222222";
    const char* expect_schema_id = "0x9f225492f8b77c264a9791f13b99c57b99a92410ee3bf45bed4fbbd0b68defc6";
    const char* expect_digest = "0x231de386da7c6a1acb23a46c53c00e53877471dff8667c21f89dbe283625d640";

    Sha256 h;
    h.update(profile);
    h.update(std::vector<unsigned char>{0x00});
    h.update(object_type);
    h.update(std::vector<unsigned char>{0x00});
    h.update(to_bytes(1, 4));
    auto schema_id = h.digest();
    std::string schema_id_hex = "0x" + to_hex(schema_id);
    printf("cpp schema_id   = %s\n", schema_id_hex.c_str());

    auto payload = hex_decode(canonical_hex);
    printf("cpp payload_len = %zu\n", payload.size());
    Sha256 h2;
    h2.update(domain);
    h2.update(schema_id);
    h2.update(to_bytes(1, 8));
    h2.update(to_bytes(1, 8));
    h2.update(to_bytes(payload.size(), 8));
    h2.update(payload);
    auto digest = h2.digest();
    std::string digest_hex = "0x" + to_hex(digest);
    printf("cpp sha256      = %s\n", digest_hex.c_str());

    bool ok = true;
    if (schema_id_hex != expect_schema_id) { printf("FAIL schema_id mismatch\n"); ok = false; }
    else printf("PASS schema_id\n");
    if (digest_hex != expect_digest) { printf("FAIL digest mismatch\n"); ok = false; }
    else printf("PASS digest matches Go reference\n");
    if (payload.size() != 212) { printf("FAIL payload_len != 212\n"); ok = false; }
    else printf("PASS payload_len 212\n");
    printf("RESULT: %s\n", ok ? "PASS" : "FAIL");
    return ok ? 0 : 1;
}