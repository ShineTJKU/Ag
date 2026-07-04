#include "aegisdrive_gateway/digital_key_policy.hpp"

#include <algorithm>

#include "aegisdrive_gateway/protocol/protocol_contract.hpp"

namespace aegisdrive {

DecisionResult DigitalKeyPolicyEngine::evaluate(const DigitalKeyRequest& request, std::time_t now) const {
    DecisionResult result;
    result.policy_id = "p0-digital-key-gateway-policy-v1";
    result.evidence_id = "evd-digital-key";
    result.anchor_status = "LOCAL_ONLY";

    auto deny = [&](const std::string& code) {
        result.decision = "DENY";
        result.risk_level = "HIGH";
        result.reason_code = code;
        result.failure_reason = code;
        return result;
    };

    if (request.authorization_id.empty()) return deny("AUTHORIZATION_NOT_FOUND");
    if (request.binding_status != "ACTIVE") return deny("BINDING_NOT_ACTIVE");
    if (request.authorization_status != "ACTIVE") return deny("AUTH_NOT_ACTIVE");
    // AUTH_REVOKED / AUTH_EXPIRED are the canonical reason codes per the
    // gateway_signed_request_contract. The protocol::kDigitalKeyEvent*
    // constants in protocol_contract.hpp carry the same values for callers
    // that prefer symbolic references.
    if (request.revoked) return deny("AUTH_REVOKED");
    if (request.valid_from > 0 && now < request.valid_from) return deny("AUTH_NOT_YET_VALID");
    if (request.valid_until > 0 && now > request.valid_until) return deny("AUTH_EXPIRED");
    if (request.subject_id != request.expected_subject_id) return deny("SUBJECT_MISMATCH");
    if (request.vehicle_id != request.expected_vehicle_id) return deny("VEHICLE_MISMATCH");
    if (request.gateway_id != request.expected_gateway_id) return deny("GATEWAY_MISMATCH");
    if (std::find(request.scopes.begin(), request.scopes.end(), request.action) == request.scopes.end()) {
        return deny("SCOPE_DENIED");
    }

    result.decision = "ALLOW";
    result.reason_code = protocol::kDigitalKeyEventAccessAllowed;
    result.failure_reason.clear();
    return result;
}

}
