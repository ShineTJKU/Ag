#include "aegisdrive_gateway/v2x_policy.hpp"

#include <cstdlib>
#include <filesystem>
#include <fstream>
#include <sstream>

#include "../third_party/json.hpp"
#include "aegisdrive_gateway/protocol/protocol_contract.hpp"

namespace aegisdrive {

namespace {

std::string candidate_pool_path() {
    const char* env = std::getenv("AEGIS_V2X_CANDIDATE_POOL_PATH");
    if (env != nullptr && *env != '\0') return env;
    return "runtime/gateway/v2x/candidate_pool.json";
}

void write_json_string(std::ostream& os, const std::string& value) {
    os << '"';
    for (char ch : value) {
        if (ch == '"' || ch == '\\') os << '\\';
        os << ch;
    }
    os << '"';
}

std::string read_file(const std::filesystem::path& path) {
    std::ifstream in(path, std::ios::binary);
    if (!in) return {};
    std::ostringstream buffer;
    buffer << in.rdbuf();
    return buffer.str();
}

}

V2XPolicyEngine::V2XPolicyEngine() : candidate_pool_path_(candidate_pool_path()) {
    load_from_file(candidate_pool_path_);
}

void V2XPolicyEngine::save_to_file(const std::string& raw_path) const {
    const auto path = std::filesystem::path(raw_path);
    if (path.has_parent_path()) {
        std::filesystem::create_directories(path.parent_path());
    }
    std::ofstream out(path, std::ios::trunc);
    if (!out) return;
    nlohmann::json root;
    root["candidates"] = nlohmann::json::array();
    for (const auto& item : candidates_) {
        const auto& c = item.second;
        root["candidates"].push_back({
            {"message_hash", c.message_hash},
            {"risk_type", c.risk_type},
            {"first_seen_at", static_cast<long long>(c.first_seen_at)},
            {"last_seen_at", static_cast<long long>(c.last_seen_at)},
            {"expires_at", static_cast<long long>(c.expires_at)},
            {"support_count", c.support_count},
            {"node_count", c.node_count},
            {"threshold", c.threshold},
            {"status", c.status},
            {"reason_code", c.reason_code},
            {"supporters", c.supporters},
        });
    }
    root["nonces_seen"] = nlohmann::json::array();
    for (const auto& nonce : seen_nonces_) {
        root["nonces_seen"].push_back(nonce);
    }
    root["pool_recovery_warning"] = pool_recovery_warning_;
    out << root.dump(2);
}

void V2XPolicyEngine::load_from_file(const std::string& raw_path) {
    candidate_pool_path_ = raw_path.empty() ? candidate_pool_path() : raw_path;
    const auto path = std::filesystem::path(candidate_pool_path_);
    candidates_.clear();
    seen_nonces_.clear();
    if (!std::filesystem::exists(path)) {
        save_to_file(candidate_pool_path_);
        return;
    }
    try {
        const auto root = nlohmann::json::parse(read_file(path));
        for (const auto& item : root.value("candidates", nlohmann::json::array())) {
            V2XCandidateSnapshot c;
            c.message_hash = item.value("message_hash", "");
            if (c.message_hash.empty()) continue;
            c.risk_type = item.value("risk_type", "v2x");
            c.first_seen_at = static_cast<std::time_t>(item.value("first_seen_at", 0LL));
            c.last_seen_at = static_cast<std::time_t>(item.value("last_seen_at", 0LL));
            c.expires_at = static_cast<std::time_t>(item.value("expires_at", 0LL));
            c.support_count = item.value("support_count", 0);
            c.node_count = item.value("node_count", c.support_count);
            c.threshold = item.value("threshold", 1);
            c.status = item.value("status", "CANDIDATE");
            c.reason_code = item.value("reason_code", "");
            for (const auto& supporter : item.value("supporters", nlohmann::json::array())) {
                if (supporter.is_string()) c.supporters.push_back(supporter.get<std::string>());
            }
            c.support_count = static_cast<int>(c.supporters.size());
            c.node_count = c.support_count;
            candidates_[c.message_hash] = c;
        }
        for (const auto& nonce : root.value("nonces_seen", nlohmann::json::array())) {
            if (nonce.is_string()) seen_nonces_.insert(nonce.get<std::string>());
        }
    } catch (...) {
        pool_recovery_warning_ = "POOL_RECOVERY";
        const auto backup = path.string() + ".corrupt";
        std::error_code ignored;
        std::filesystem::rename(path, backup, ignored);
        candidates_.clear();
        seen_nonces_.clear();
        save_to_file(candidate_pool_path_);
    }
}

void V2XPolicyEngine::prune_expired(std::time_t now) {
    bool changed = false;
    for (auto& item : candidates_) {
        auto& c = item.second;
        if (c.status != "EXPIRED" && c.expires_at > 0 && now > c.expires_at) {
            c.status = "EXPIRED";
            c.reason_code = "CANDIDATE_TTL_EXPIRED";
            changed = true;
        }
    }
    if (changed) save_to_file(candidate_pool_path_);
}

std::vector<V2XCandidateSnapshot> V2XPolicyEngine::get_candidates() const {
    std::vector<V2XCandidateSnapshot> result;
    for (const auto& item : candidates_) result.push_back(item.second);
    return result;
}

void V2XPolicyEngine::clear_candidates() {
    candidates_.clear();
    seen_nonces_.clear();
    save_to_file(candidate_pool_path_);
}

DecisionResult V2XPolicyEngine::evaluate(const V2XMessage& message, std::time_t now) {
    prune_expired(now);
    DecisionResult result;
    result.policy_id = "p0-v2x-gateway-policy-v1";
    result.evidence_id = "evd-v2x";
    result.anchor_status = "LOCAL_ONLY";

    auto reject = [&](const std::string& code) {
        result.decision = "REJECTED";
        result.risk_level = "HIGH";
        result.reason_code = code;
        result.failure_reason = code;
        return result;
    };

    if (message.nonce.empty() || seen_nonces_.count(message.nonce) > 0) {
        save_to_file(candidate_pool_path_);
        return reject(aegisdrive::protocol::kV2XReasonReplayAttackDetected);
    }
    seen_nonces_.insert(message.nonce);
    if (std::llabs(static_cast<long long>(now - message.timestamp)) > 30) {
        save_to_file(candidate_pool_path_);
        return reject(aegisdrive::protocol::kV2XReasonFreshnessCheckFailed);
    }
    if (!message.sender_trusted) {
        save_to_file(candidate_pool_path_);
        return reject(aegisdrive::protocol::kV2XReasonTrustScoreTooLow);
    }
    if (message.sender_revoked) {
        save_to_file(candidate_pool_path_);
        return reject(aegisdrive::protocol::kV2XReasonSubjectRevoked);
    }
    auto& candidate = candidates_[message.message_hash];
    if (candidate.message_hash.empty()) {
        candidate.message_hash = message.message_hash;
        candidate.risk_type = "v2x";
        candidate.first_seen_at = now;
        candidate.expires_at = now + 60;
    }
    candidate.last_seen_at = now;
    candidate.threshold = message.threshold;

    if (message.ttl_expired || now > candidate.expires_at) {
        candidate.status = "EXPIRED";
        candidate.reason_code = "CANDIDATE_TTL_EXPIRED";
        save_to_file(candidate_pool_path_);
        result.decision = "EXPIRED";
        result.reason_code = "CANDIDATE_TTL_EXPIRED";
        result.failure_reason = "CANDIDATE_TTL_EXPIRED";
        return result;
    }
    bool new_supporter = true;
    for (const auto& supporter : candidate.supporters) {
        if (supporter == message.sender_id) {
            new_supporter = false;
            break;
        }
    }
    if (new_supporter) {
        candidate.supporters.push_back(message.sender_id);
    }
    candidate.support_count = static_cast<int>(candidate.supporters.size());
    candidate.node_count = candidate.support_count;

    if (candidate.support_count < candidate.threshold) {
        candidate.status = "CANDIDATE";
        candidate.reason_code = "THRESHOLD_NOT_MET";
        save_to_file(candidate_pool_path_);
        result.decision = "CANDIDATE";
        result.reason_code = "THRESHOLD_NOT_MET";
        result.failure_reason = "THRESHOLD_NOT_MET";
        return result;
    }
    candidate.status = "CONFIRMED";
    candidate.reason_code = "V2X_THRESHOLD_CONFIRMED";
    save_to_file(candidate_pool_path_);
    result.decision = "CONFIRMED";
    result.reason_code = "V2X_THRESHOLD_CONFIRMED";
    result.failure_reason.clear();
    return result;
}

V2XCandidateSnapshot V2XPolicyEngine::candidate_state(const std::string& message_hash) const {
    auto it = candidates_.find(message_hash);
    if (it == candidates_.end()) {
        V2XCandidateSnapshot empty;
        empty.message_hash = message_hash;
        return empty;
    }
    return it->second;
}

}
