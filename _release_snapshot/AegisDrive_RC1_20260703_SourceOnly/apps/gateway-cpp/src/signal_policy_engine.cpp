#include "aegisdrive_gateway/signal_policy_engine.hpp"

namespace aegisdrive {

DecisionResult SignalPolicyEngine::evaluate(const std::string& path, const SignalValue& value, long long timestamp_seconds) {
    auto findings = validator_.validate(path, value);
    auto replay_findings = replay_detector_.inspect(path, timestamp_seconds);
    findings.insert(findings.end(), replay_findings.begin(), replay_findings.end());
    auto flood_findings = flood_detector_.inspect(path, timestamp_seconds);
    findings.insert(findings.end(), flood_findings.begin(), flood_findings.end());
    DecisionResult result = risk_detector_.from_findings(findings);
    if (result.decision == "ALLOW") {
        result.policy_id = "phase12.10-signal-risk-v1";
        result.reason_code = "signal_allowed";
        result.evidence_required = false;
        result.anchor_status = "NOT_REQUIRED";
    }
    return result;
}

}
