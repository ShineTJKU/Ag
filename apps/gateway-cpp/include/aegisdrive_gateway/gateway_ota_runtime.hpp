#pragma once

#include <string>

#include "../third_party/json.hpp"
#include "gateway_identity_manager.hpp"

namespace aegisdrive {

class GatewayOtaRuntime {
public:
    nlohmann::json install(const nlohmann::json& payload);
    nlohmann::json install(const nlohmann::json& payload, const GatewayProfile& profile);

    // Returns current OTA progress for the given vehicle. Scans the
    // runtime/vehicles/{vehicle_id}/ota/*/*/ota_progress.json files and returns
    // the most recently written one. Returns an IDLE progress blob if no install
    // has been observed.
    nlohmann::json get_progress(const std::string& vehicle_id) const;

    // Returns installed version info derived from the slot_state.json file
    // (active partition, rollback availability, last install release id/time).
    nlohmann::json get_status(const std::string& vehicle_id) const;

private:
    static std::string runtime_root();
    static std::string vehicle_runtime_root();
};

}
