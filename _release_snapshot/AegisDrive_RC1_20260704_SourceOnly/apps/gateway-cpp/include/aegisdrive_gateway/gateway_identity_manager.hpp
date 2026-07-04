#pragma once

#include <map>
#include <string>

#include "../third_party/json.hpp"

namespace aegisdrive {

struct GatewayProfile {
    std::string gateway_id;
    std::string vehicle_id;
    std::string public_key_fingerprint;
    std::string previous_public_key_fingerprint;
    std::string public_key;
    std::string private_key_path;
    std::string cloud_base_url;
    std::string binding_status = "WAITING_GATEWAY";
    std::string cloud_verified_binding_status = "WAITING_GATEWAY";
    std::string profile_sync_status = "NOT_SYNCED";
    std::string last_profile_sync_at;
    std::string last_profile_error;
    long long profile_fresh_until = 0;
    bool local_profile_loaded = false;
};

class GatewayIdentityManager {
public:
    void initialize();
    const GatewayProfile& profile() const { return profile_; }
    GatewayProfile current_profile() const { return profile_; }
    bool binding_active() const;
    bool cloud_profile_verified() const;
    std::string binding_block_reason() const;
    nlohmann::json profile_json() const;

    // sign_request builds the canonical gateway request-signature headers for
    // an outbound HTTP request. The returned map contains:
    //   X-Aegis-Vehicle-Id, X-Aegis-Gateway-Id, X-Aegis-Identity-Id,
    //   X-Aegis-Timestamp, X-Aegis-Nonce, X-Aegis-Signature,
    //   X-Aegis-Signature-Algorithm
    // Returns an empty map when the gateway does not have a usable P-256
    // private key (e.g. on non-Windows platforms or before enrollment).
    std::map<std::string, std::string> sign_request(const std::string& method,
                                                    const std::string& path,
                                                    const std::string& body) const;

    // prove_possession signs the enrollment proof-of-possession signing base
    //   vehicle_id|gateway_id|public_key_fingerprint|pairing_token|nonce
    // and returns the hex-encoded ASN.1 DER signature. Returns an empty
    // string when signing is unavailable.
    std::string prove_possession(const std::string& pairing_token,
                                 const std::string& nonce) const;

    // refresh_profile pulls a fresh profile from the cloud API. Callers should
    // invoke this before binding_active() when handling a security-critical
    // request (e.g. OTA install) so that the 5-minute freshness window does
    // not cause a stale PROFILE_STALE rejection on an actually-ACTIVE binding.
    bool refresh_profile();

private:
    bool load_profile();
    void save_profile() const;
    void ensure_private_key();
    bool enroll_with_cloud();
    bool pull_profile();

    GatewayProfile profile_;
    std::string profile_path_;
};

}
