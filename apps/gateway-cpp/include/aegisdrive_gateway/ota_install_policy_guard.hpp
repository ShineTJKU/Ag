#pragma once

#include "campaign_policy_guard.hpp"
#include "decision_result.hpp"

namespace aegisdrive {

struct OtaInstallPolicyInput {
    CampaignPolicyInput campaign_input;
    std::string merkle_root;
};

class OtaInstallPolicyGuard {
public:
    DecisionResult evaluate(const OtaInstallPolicyInput& input) const;
};

}
