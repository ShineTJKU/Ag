#pragma once

#include <string>

#include "decision_result.hpp"

namespace aegisdrive {

struct CampaignPolicyInput {
    std::string package_type;
    std::string current_version;
    std::string base_version;
    std::string target_version;
    std::string publisher_id;
    std::string valid_until;
    std::string package_hash;
    bool revoked = false;
    bool expired = false;
};

class CampaignPolicyGuard {
public:
    DecisionResult evaluate(const CampaignPolicyInput& input) const;
};

}
