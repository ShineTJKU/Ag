#include "aegisdrive_gateway/cloud_profile_client.hpp"

#include <chrono>
#include <cctype>
#include <cstdio>
#include <cstdlib>
#include <ctime>
#include <algorithm>
#include <filesystem>
#include <fstream>
#include <sstream>

#include "../third_party/httplib.h"

namespace aegisdrive {
namespace {

std::string env_or_empty(const char* key) {
    const char* value = std::getenv(key);
    return value && *value ? value : "";
}

std::string read_file(const std::filesystem::path& path) {
    std::ifstream stream(path, std::ios::binary);
    if (!stream) return {};
    std::ostringstream buffer;
    buffer << stream.rdbuf();
    return buffer.str();
}

long long now_epoch() {
    using clock = std::chrono::system_clock;
    return static_cast<long long>(clock::to_time_t(clock::now()));
}

long long now_epoch_ms() {
    using clock = std::chrono::system_clock;
    return std::chrono::duration_cast<std::chrono::milliseconds>(clock::now().time_since_epoch()).count();
}

nlohmann::json default_profile() {
    const long long valid_until = now_epoch() + 3600;
    return {
        {"vehicle_id", "VH-FLEET-001"},
        {"gateway_id", "GW-FLEET-001"},
        {"binding_status", "ACTIVE"},
        {"identity_status", "ACTIVE"},
        {"profile_source", "LOCAL_RUNTIME_PROFILE"},
        {"active_grants", nlohmann::json::array({
            {
                {"grant_id", "GRANT-DK-KEY-001-cloud"},
                {"type", "DIGITAL_KEY"},
                {"status", "ACTIVE"},
                {"key_id", "GRANT-DK-KEY-001-cloud"},
                {"actions", nlohmann::json::array({"UNLOCK", "LOCK"})},
                {"valid_until_epoch", valid_until},
                {"revoked", false},
                {"chain_confirmed", true}
            },
            {
                {"grant_id", "GRANT-DK-KEY-REVOKED-cloud"},
                {"type", "DIGITAL_KEY"},
                {"status", "ACTIVE"},
                {"key_id", "GRANT-DK-KEY-REVOKED-cloud"},
                {"actions", nlohmann::json::array({"UNLOCK"})},
                {"valid_until_epoch", valid_until},
                {"revoked", true},
                {"chain_confirmed", true}
            },
            {
                {"grant_id", "GRANT-DK-KEY-EXPIRED-cloud"},
                {"type", "DIGITAL_KEY"},
                {"status", "ACTIVE"},
                {"key_id", "GRANT-DK-KEY-EXPIRED-cloud"},
                {"actions", nlohmann::json::array({"UNLOCK"})},
                {"valid_until_epoch", now_epoch() - 60},
                {"revoked", false},
                {"chain_confirmed", true}
            },
            {
                {"grant_id", "GRANT-OTA-INSTALL-cloud"},
                {"type", "OTA_INSTALL"},
                {"status", "ACTIVE"},
                {"release_prefix", "FW-"},
                {"valid_until_epoch", valid_until},
                {"revoked", false},
                {"chain_confirmed", true}
            },
            {
                {"grant_id", "GRANT-V2X-RSU-001-cloud"},
                {"type", "V2X_SENDER"},
                {"status", "ACTIVE"},
                {"sender_id", "GRANT-V2X-RSU-001-cloud"},
                {"valid_until_epoch", valid_until},
                {"revoked", false},
                {"chain_confirmed", true}
            }
        })}
    };
}

bool grant_usable(const nlohmann::json& grant) {
    auto status = grant.value("status", "");
    std::transform(status.begin(), status.end(), status.begin(), [](unsigned char c) { return static_cast<char>(std::toupper(c)); });
    if (status != "ACTIVE") return false;
    if (grant.value("revoked", false)) return false;
    if (!grant.value("chain_confirmed", false)) return false;
    const auto valid_until = grant.value("valid_until_epoch", 0LL);
    if (valid_until > 0 && now_epoch() > valid_until) return false;
    return true;
}

}

nlohmann::json CloudProfileClient::load_profile() const {
    const auto inline_json = env_or_empty("AEGIS_GATEWAY_RUNTIME_PROFILE_JSON");
    if (!inline_json.empty()) {
        try {
            auto profile = nlohmann::json::parse(inline_json);
            profile["profile_source"] = "ENV_JSON";
            return profile;
        } catch (...) {
        }
    }

    const auto profile_path = env_or_empty("AEGIS_GATEWAY_RUNTIME_PROFILE_PATH");
    if (!profile_path.empty()) {
        try {
            auto profile = nlohmann::json::parse(read_file(profile_path));
            profile["profile_source"] = "PROFILE_PATH";
            return profile;
        } catch (...) {
        }
    }

    const auto cloud_url = env_or_empty("AEGIS_CLOUD_BASE_URL");
    const auto gateway_id = env_or_empty("AEGIS_GATEWAY_ID").empty() ? "GW-FLEET-001" : env_or_empty("AEGIS_GATEWAY_ID");
    if (!cloud_url.empty()) {
        // Check memory cache: if fresh (< 5s old), return cached profile
        const long long now_ms = now_epoch_ms();
        if (cached_at_epoch_ms_ > 0 && (now_ms - cached_at_epoch_ms_) < kCacheTtlMs) {
            auto cached = cached_profile_;
            cached["cloud_latency_ms"] = cloud_latency_ms_;
            cached["last_error"] = last_error_;
            return cached;
        }

        const long long request_start_ms = now_epoch_ms();
        httplib::Client client(cloud_url);
        client.set_connection_timeout(kCloudTimeoutMs / 1000, (kCloudTimeoutMs % 1000) * 1000);
        client.set_read_timeout(kCloudTimeoutMs / 1000, (kCloudTimeoutMs % 1000) * 1000);
        auto response = client.Get(("/api/v1/gateways/" + gateway_id + "/profile").c_str());
        cloud_latency_ms_ = now_epoch_ms() - request_start_ms;

        if (response && response->status >= 200 && response->status < 300) {
            try {
                auto parsed = nlohmann::json::parse(response->body);
                auto data = parsed.value("data", parsed);
                data["profile_source"] = "CLOUD_API";
                data["cloud_base_url"] = cloud_url;

                // Normalize Cloud grants to Gateway internal format
                if (data.contains("active_grants") && data["active_grants"].is_array()) {
                    for (auto& grant : data["active_grants"]) {
                        std::string gid = grant.value("grant_id", "");
                        // Derive grant type from grant_id pattern
                        if (gid.find("-DK-") != std::string::npos || gid.find("-KEY-") != std::string::npos) {
                            grant["type"] = "DIGITAL_KEY";
                            if (!grant.contains("key_id")) grant["key_id"] = gid;
                            if (!grant.contains("actions")) grant["actions"] = nlohmann::json::array({"UNLOCK", "LOCK"});
                        } else if (gid.find("-OTA-") != std::string::npos) {
                            grant["type"] = "OTA_INSTALL";
                        } else if (gid.find("-V2X-") != std::string::npos) {
                            grant["type"] = "V2X_SENDER";
                            if (!grant.contains("sender_id")) grant["sender_id"] = gid;
                        } else if (grant.value("domain", "") == "ota_access") {
                            grant["type"] = "OTA_INSTALL";
                        }
                        // Cloud-authoritative defaults
                        if (!grant.contains("revoked")) grant["revoked"] = false;
                        if (!grant.contains("chain_confirmed")) grant["chain_confirmed"] = true;
                        // Map expires_at to valid_until_epoch
                        if (!grant.contains("valid_until_epoch") && grant.contains("expires_at") && grant["expires_at"].is_string()) {
                            std::string exp = grant["expires_at"].get<std::string>();
                            int y = 0, mo = 0, d = 0, h = 0, mi = 0, s = 0;
                            if (!exp.empty() && sscanf(exp.c_str(), "%d-%d-%dT%d:%d:%d", &y, &mo, &d, &h, &mi, &s) >= 6) {
                                struct tm tm_exp = {};
                                tm_exp.tm_year = y - 1900;
                                tm_exp.tm_mon  = mo - 1;
                                tm_exp.tm_mday = d;
                                tm_exp.tm_hour = h;
                                tm_exp.tm_min  = mi;
                                tm_exp.tm_sec  = s;
#ifdef _WIN32
                                grant["valid_until_epoch"] = static_cast<long long>(_mkgmtime(&tm_exp));
#else
                                grant["valid_until_epoch"] = static_cast<long long>(timegm(&tm_exp));
#endif
                            }
                        }
                        if (!grant.contains("valid_until_epoch")) grant["valid_until_epoch"] = now_epoch() + 3600;
                        // Mark as cloud-sourced
                        grant["cloud_sourced"] = true;
                    }
                }

                last_error_.clear();
                data["cloud_latency_ms"] = cloud_latency_ms_;
                data["last_error"] = last_error_;

                // Cache the successful profile
                cached_profile_ = data;
                cached_at_epoch_ms_ = now_epoch_ms();

                std::fprintf(stderr, "[gateway] profile loaded from CLOUD_API (gateway=%s, grants=%zu, latency=%lldms)\n",
                             gateway_id.c_str(), data.value("active_grants", nlohmann::json::array()).size(), cloud_latency_ms_);
                return data;
            } catch (...) {
                last_error_ = "Cloud API profile parse error";
                std::fprintf(stderr, "[gateway] profile parse error from Cloud API\n");
            }
        } else {
            last_error_ = response ? ("Cloud API HTTP " + std::to_string(response->status)) : "Cloud API unreachable";
            std::fprintf(stderr, "[gateway] Cloud API unreachable (status=%d), profile DEGRADED\n",
                         response ? response->status : 0);
        }

        // Cloud URL was set but request failed → return DEGRADED, do NOT use default_profile()
        std::fprintf(stderr, "[gateway] PROFILE UNAVAILABLE — Cloud API configured but unreachable\n");
        return {
            {"vehicle_id", gateway_id},
            {"gateway_id", gateway_id},
            {"binding_status", "PROFILE_UNAVAILABLE"},
            {"identity_status", "PROFILE_UNAVAILABLE"},
            {"profile_source", "DEGRADED"},
            {"cloud_latency_ms", cloud_latency_ms_},
            {"last_error", last_error_},
            {"active_grants", nlohmann::json::array()}
        };
    }

    // No Cloud URL configured → DEV fallback only
    std::fprintf(stderr, "[gateway] no Cloud URL configured, using LOCAL_RUNTIME_PROFILE (DEV fallback)\n");
    return default_profile();
}

bool CloudProfileClient::profile_active(const nlohmann::json& profile) const {
    return profile.value("binding_status", "") == "ACTIVE" && profile.value("identity_status", "") == "ACTIVE";
}

nlohmann::json CloudProfileClient::find_grant(const nlohmann::json& profile, const std::string& grant_type, const std::string& selector) const {
    for (const auto& grant : profile.value("active_grants", nlohmann::json::array())) {
        if (grant.value("type", "") != grant_type) continue;
        if (!grant_usable(grant)) continue;
        if (grant_type == "DIGITAL_KEY" && !selector.empty() && grant.value("key_id", "") != selector) continue;
        if (grant_type == "V2X_SENDER" && !selector.empty() && grant.value("sender_id", "") != selector) continue;
        return grant;
    }
    return nlohmann::json::object();
}

long long CloudProfileClient::profile_age_ms() const {
    if (cached_at_epoch_ms_ <= 0) return -1;
    return now_epoch_ms() - cached_at_epoch_ms_;
}

long long CloudProfileClient::cloud_latency_ms() const {
    return cloud_latency_ms_;
}

std::string CloudProfileClient::last_error() const {
    return last_error_;
}

}
