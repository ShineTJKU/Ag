// test_ecdsa_p256_verify.cpp - RM2-08C: the dependency-free C++ low-S ECDSA-P256
// strict verifier. Golden known-answer vectors computed by an independent Python
// ECDSA reference (NOT this code path). Covers: valid low-S verify, high-S twin
// rejection (mandatory low-S), tampered signature, wrong public key, empty DER.
#include "aegisdrive_gateway/ecdsa_p256_verify.hpp"

#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

namespace {

std::vector<unsigned char> hex_decode(const std::string& h) {
    std::vector<unsigned char> out;
    for (std::size_t i = 0; i + 1 < h.size(); i += 2) {
        auto nib = [](char c) -> unsigned char {
            if (c >= '0' && c <= '9') return (unsigned char)(c - '0');
            if (c >= 'a' && c <= 'f') return (unsigned char)(c - 'a' + 10);
            if (c >= 'A' && c <= 'F') return (unsigned char)(c - 'A' + 10);
            return 0;
        };
        out.push_back((unsigned char)((nib(h[i]) << 4) | nib(h[i + 1])));
    }
    return out;
}

void expect(bool cond, const std::string& msg) {
    if (!cond) throw std::runtime_error("ASSERT FAIL: " + msg);
}

}  // namespace

int main() {
    try {
        const std::string PUB_X = "60fed4ba255a9d31c961eb74c6356d68c049b8923b61fa6ce669622e60f29fb6";
        const std::string PUB_Y = "7903fe1008b8bc99a41ae9e95628bc64f2f1b20c2d7e9f5177a3c294d4462299";
        const std::string DIGEST_A = "b5b65f1f80ec96f76048b20465111885422bf7afd885c7610d60944798667ec0";
        const std::string SIG_A_LOW = "3045022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd9202205b30458df2f08ba8aabd91542fc04fc22293a90cc4e00a9515ee528c6dcf4684";
        const std::string SIG_A_HIGH = "3046022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd92022100a4cfba710d0f745855426eabd03fb03d9a5351a0e23793efddcb78368e93decd";
        const std::string DIGEST_B = "b37584e3229e017d816e0e27aa001048f13de7d5aaf1ac56f5851d3561cca940";
        const std::string SIG_B = "3044022064e92f4389ab7fbf9358030507995c04add942c10e8d859344dae8f16993ad530220423855fd1a136b4cd83262eba37c0beb9dd0758adcd9d4c95170781db2bce41c";

        auto pubx = hex_decode(PUB_X);
        auto puby = hex_decode(PUB_Y);
        auto da = hex_decode(DIGEST_A);
        auto db = hex_decode(DIGEST_B);
        auto sa_low = hex_decode(SIG_A_LOW);
        auto sa_high = hex_decode(SIG_A_HIGH);
        auto sb = hex_decode(SIG_B);

        // 1. valid low-S signature over digest A -> true
        expect(aegisdrive::offline::verify_low_s_ecdsa_p256(da.data(), pubx.data(), puby.data(), sa_low),
               "valid low-S sig should verify");
        // 2. high-S twin over digest A -> false (low-S mandatory)
        expect(!aegisdrive::offline::verify_low_s_ecdsa_p256(da.data(), pubx.data(), puby.data(), sa_high),
               "high-S twin must be rejected");
        // 3. valid low-S signature over digest B -> true
        expect(aegisdrive::offline::verify_low_s_ecdsa_p256(db.data(), pubx.data(), puby.data(), sb),
               "valid digest-B sig should verify");
        // 4. tampered signature (flip a bit) -> false
        auto tampered = sa_low;
        tampered[tampered.size() - 1] ^= 0x01;
        expect(!aegisdrive::offline::verify_low_s_ecdsa_p256(da.data(), pubx.data(), puby.data(), tampered),
               "tampered sig must be rejected");
        // 5. wrong public key -> false
        auto wrongx = pubx;
        wrongx[0] ^= 0x01;
        expect(!aegisdrive::offline::verify_low_s_ecdsa_p256(da.data(), wrongx.data(), puby.data(), sa_low),
               "wrong public key must be rejected");
        // 6. r,s not in [1, n-1]: zero-length / empty der -> false
        std::vector<unsigned char> empty;
        expect(!aegisdrive::offline::verify_low_s_ecdsa_p256(da.data(), pubx.data(), puby.data(), empty),
               "empty der must be rejected");

        std::cout << "PASS test_ecdsa_p256_verify\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_ecdsa_p256_verify: " << exc.what() << "\n";
        return 1;
    }
}


