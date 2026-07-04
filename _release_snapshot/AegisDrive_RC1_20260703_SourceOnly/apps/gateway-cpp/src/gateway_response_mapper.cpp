#include "aegisdrive_gateway/gateway_response_mapper.hpp"

namespace aegisdrive {

nlohmann::json GatewayResponseMapper::success(const DecisionResult& result, const std::string& request_id, const std::string& trace_id) {
    return {
        {"service", "aegisdrive-gateway-cpp"},
        {"status", "ok"},
        {"decision", result.decision},
        {"risk_level", result.risk_level},
        {"policy_id", result.policy_id},
        {"reason_code", result.reason_code},
        {"failure_reason", result.failure_reason.empty() ? nullptr : nlohmann::json(result.failure_reason)},
        {"evidence_required", result.evidence_required},
        {"evidence_id", result.evidence_id.empty() ? nullptr : nlohmann::json(result.evidence_id)},
        {"anchor_status", result.anchor_status},
        {"tx_hash", result.tx_hash.empty() ? nullptr : nlohmann::json(result.tx_hash)},
        {"block_number", result.block_number == 0 ? nullptr : nlohmann::json(result.block_number)},
        {"trace_id", trace_id},
        {"request_id", request_id},
        {"findings", result.findings},
    };
}

nlohmann::json GatewayResponseMapper::error(const std::string& policy_id, const std::string& reason_code, const std::string& failure_reason, const std::string& request_id, const std::string& trace_id) {
    DecisionResult result;
    result.decision = "REJECT";
    result.risk_level = "HIGH";
    result.policy_id = policy_id;
    result.reason_code = reason_code;
    result.failure_reason = failure_reason;
    result.evidence_required = true;
    result.evidence_id = "evd-validation";
    result.anchor_status = "PENDING";
    return {
        {"service", "aegisdrive-gateway-cpp"},
        {"status", "error"},
        {"decision", result.decision},
        {"risk_level", result.risk_level},
        {"policy_id", result.policy_id},
        {"reason_code", result.reason_code},
        {"failure_reason", result.failure_reason},
        {"evidence_required", result.evidence_required},
        {"evidence_id", result.evidence_id},
        {"anchor_status", result.anchor_status},
        {"trace_id", trace_id},
        {"request_id", request_id},
    };
}

}
