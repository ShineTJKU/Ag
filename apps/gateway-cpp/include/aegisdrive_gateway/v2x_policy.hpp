#pragma once

#include <ctime>
#include <map>
#include <set>
#include <string>
#include <vector>

#include "decision_result.hpp"

namespace aegisdrive {

struct V2XMessage {
    std::string sender_id;
    std::string message_hash;
    std::string nonce;
    std::time_t timestamp = 0;
    bool sender_trusted = false;
    bool sender_revoked = false;
    int support_count = 0;
    int threshold = 1;
    bool ttl_expired = false;
};

struct V2XCandidateSnapshot {
    std::string message_hash;
    std::string risk_type;
    std::time_t first_seen_at = 0;
    std::time_t last_seen_at = 0;
    std::time_t expires_at = 0;
    int support_count = 0;
    int node_count = 0;
    int threshold = 1;
    std::string status = "CANDIDATE";
    std::string reason_code;
    std::vector<std::string> supporters;
};

class V2XPolicyEngine {
public:
    V2XPolicyEngine();
    DecisionResult evaluate(const V2XMessage& message, std::time_t now);
    V2XCandidateSnapshot candidate_state(const std::string& message_hash) const;
    void load_from_file(const std::string& path);
    void save_to_file(const std::string& path) const;
    void prune_expired(std::time_t now);
    std::vector<V2XCandidateSnapshot> get_candidates() const;
    void clear_candidates();

private:
    std::string candidate_pool_path_;
    std::string pool_recovery_warning_;
    std::set<std::string> seen_nonces_;
    std::map<std::string, V2XCandidateSnapshot> candidates_;
};

}
