#pragma once

#include <string>

#include "decision_result.hpp"
#include "signal_flood_detector.hpp"
#include "signal_replay_detector.hpp"
#include "signal_risk_detector.hpp"
#include "vss_signal_validator.hpp"

namespace aegisdrive {

class SignalPolicyEngine {
public:
    DecisionResult evaluate(const std::string& path, const SignalValue& value, long long timestamp_seconds);

private:
    VssSignalValidator validator_;
    SignalReplayDetector replay_detector_;
    SignalFloodDetector flood_detector_;
    SignalRiskDetector risk_detector_;
};

}
