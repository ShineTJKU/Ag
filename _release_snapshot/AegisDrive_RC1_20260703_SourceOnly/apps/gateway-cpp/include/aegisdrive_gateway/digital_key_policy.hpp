#pragma once

#include <ctime>
#include <string>
#include <vector>

#include "decision_result.hpp"

namespace aegisdrive {

struct DigitalKeyRequest {
    std::string authorization_id;
    std::string authorization_status;
    std::string subject_id;
    std::string expected_subject_id;
    std::string vehicle_id;
    std::string expected_vehicle_id;
    std::string gateway_id;
    std::string expected_gateway_id;
    std::string action;
    std::string binding_status = "WAITING_GATEWAY";
    std::vector<std::string> scopes;
    std::time_t valid_from = 0;
    std::time_t valid_until = 0;
    bool revoked = false;
};

class DigitalKeyPolicyEngine {
public:
    DecisionResult evaluate(const DigitalKeyRequest& request, std::time_t now) const;
};

}
