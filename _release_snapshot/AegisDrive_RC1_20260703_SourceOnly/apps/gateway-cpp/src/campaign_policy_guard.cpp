#include "aegisdrive_gateway/campaign_policy_guard.hpp"

namespace aegisdrive {

DecisionResult CampaignPolicyGuard::evaluate(const CampaignPolicyInput& input) const {
    DecisionResult result;
    result.policy_id = "phase12.10-campaign-policy-v1";
    result.evidence_id = "evd-campaign-001";
    if (input.revoked) {
        result.decision = "REJECT";
        result.risk_level = "HIGH";
        result.reason_code = "revoked_campaign";
        result.failure_reason = "revoked_campaign";
        return result;
    }
    if (input.expired) {
        result.decision = "REJECT";
        result.risk_level = "HIGH";
        result.reason_code = "expired_campaign";
        result.failure_reason = "expired_campaign";
        return result;
    }
    if (input.target_version < input.current_version) {
        result.decision = "REJECT";
        result.risk_level = "HIGH";
        result.reason_code = "rollback_version";
        result.failure_reason = "rollback_version";
        return result;
    }
    if (input.package_type == "delta" && input.base_version != input.current_version) {
        result.decision = "REJECT";
        result.risk_level = "HIGH";
        result.reason_code = "delta_base_version_mismatch";
        result.failure_reason = "base_version_mismatch";
        return result;
    }
    if (input.publisher_id.empty() || input.publisher_id.find("OTA_PUBLISHER_") != 0) {
        result.decision = "REJECT";
        result.risk_level = "HIGH";
        result.reason_code = "invalid_publisher";
        result.failure_reason = "invalid_publisher";
        return result;
    }
    if (input.package_hash.empty()) {
        result.decision = "REJECT";
        result.risk_level = "HIGH";
        result.reason_code = "missing_package_hash";
        result.failure_reason = "missing_package_hash";
        return result;
    }
    result.reason_code = "campaign_allowed";
    result.evidence_required = false;
    result.anchor_status = "NOT_REQUIRED";
    return result;
}

}
