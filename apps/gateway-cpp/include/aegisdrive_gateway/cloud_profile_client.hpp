#pragma once

#include <string>

#include "../third_party/json.hpp"

namespace aegisdrive {

class CloudProfileClient {
public:
    nlohmann::json load_profile() const;
    bool profile_active(const nlohmann::json& profile) const;
    nlohmann::json find_grant(const nlohmann::json& profile, const std::string& grant_type, const std::string& selector = "") const;

    long long profile_age_ms() const;
    long long cloud_latency_ms() const;
    std::string last_error() const;

private:
    static constexpr long long kCacheTtlMs = 5000;
    static constexpr long long kCloudTimeoutMs = 2000;

    mutable nlohmann::json cached_profile_;
    mutable long long cached_at_epoch_ms_ = 0;
    mutable long long cloud_latency_ms_ = 0;
    mutable std::string last_error_;
};

}
