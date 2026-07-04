#pragma once

#include <string>

#include "../third_party/json.hpp"

namespace aegisdrive {

struct VehicleEnvelopeInput {
    std::string event_type;
    std::string vehicle_id;
    std::string gateway_id;
    std::string boot_id;
    std::string flow_id;
    std::string request_id;
    std::string correlation_id;
    std::string key_version;
    std::string policy_version;
    nlohmann::json payload;
};

nlohmann::json build_vehicle_envelope(const VehicleEnvelopeInput& input, const std::string& hmac_secret);

}
