#include "aegisdrive_gateway/ota_install_policy_guard.hpp"

namespace aegisdrive {

DecisionResult OtaInstallPolicyGuard::evaluate(const OtaInstallPolicyInput& input) const {
    CampaignPolicyGuard campaign_guard;
    DecisionResult result = campaign_guard.evaluate(input.campaign_input);
    result.policy_id = "phase12.10-ota-install-v1";
    if (result.decision != "ALLOW") {
        return result;
    }
    if (input.merkle_root.empty()) {
        result.decision = "REJECT";
        result.risk_level = "HIGH";
        result.reason_code = "missing_merkle_root";
        result.failure_reason = "manifest missing merkle_root";
        return result;
    }
    result.reason_code = "ota_install_allowed";
    result.failure_reason.clear();
    return result;
}

}
