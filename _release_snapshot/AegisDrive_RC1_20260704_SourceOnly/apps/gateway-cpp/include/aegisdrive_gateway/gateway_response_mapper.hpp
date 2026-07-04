#pragma once

#include <string>

#include "../third_party/json.hpp"
#include "decision_result.hpp"

namespace aegisdrive {

class GatewayResponseMapper {
public:
    static nlohmann::json success(const DecisionResult& result, const std::string& request_id, const std::string& trace_id);
    static nlohmann::json error(const std::string& policy_id, const std::string& reason_code, const std::string& failure_reason, const std::string& request_id, const std::string& trace_id);
};

}
