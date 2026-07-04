#include "aegisdrive_gateway/signal_risk_detector.hpp"

namespace aegisdrive {

DecisionResult SignalRiskDetector::from_findings(const std::vector<std::string>& findings) const {
    DecisionResult result;
    result.evidence_id = "evd-risk-001";
    result.findings = findings;
    if (!findings.empty()) {
        result.risk_level = "HIGH";
        result.decision = "REJECT";
        result.reason_code = findings.front();
        result.failure_reason = findings.front();
    }
    return result;
}

}
