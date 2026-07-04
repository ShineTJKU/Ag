#pragma once

#include <string>
#include <vector>

namespace aegisdrive {

struct DecisionResult {
    std::string decision = "ALLOW";
    std::string risk_level = "LOW";
    std::string policy_id = "phase12.10-gateway-default-v1";
    std::string reason_code = "allowed";
    std::string failure_reason;
    std::string evidence_id;
    bool evidence_required = true;
    std::string anchor_status = "PENDING";
    std::string tx_hash;
    long long block_number = 0;
    std::vector<std::string> findings;
};

}
