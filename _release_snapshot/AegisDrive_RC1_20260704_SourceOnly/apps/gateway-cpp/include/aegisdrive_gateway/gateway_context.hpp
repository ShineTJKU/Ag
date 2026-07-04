#pragma once

#include <string>

namespace aegisdrive {

struct GatewayContext {
    std::string vehicle_id = "VEHICLE_001";
    std::string gateway_id = "GATEWAY_001";
    double vehicle_speed = 0.0;
    bool digital_key_unlock = false;
    std::string road_hazard = "none";
    std::string ota_status = "idle";
    std::string ota_active_slot = "A";
    std::string ota_install_result = "unknown";
    std::string ota_target_version;
    std::string manifest_package_hash;
    std::string attested_package_hash;
    bool update_agent_recorded_install = false;
};

}
