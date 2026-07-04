#pragma once

#include <vector>

#include "decision_result.hpp"

namespace aegisdrive {

class SignalRiskDetector {
public:
    DecisionResult from_findings(const std::vector<std::string>& findings) const;
};

}
