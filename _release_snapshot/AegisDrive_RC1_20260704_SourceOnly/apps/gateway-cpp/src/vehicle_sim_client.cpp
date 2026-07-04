#include "aegisdrive_gateway/vehicle_sim_client.hpp"

#include <cstdlib>

#include "../third_party/httplib.h"
#include "../third_party/json.hpp"

namespace aegisdrive {
namespace {

std::string sim_base_url() {
    const char* value = std::getenv("AEGIS_VEHICLE_SIM_URL");
    if (value && *value) return value;
    value = std::getenv("AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL");
    return value && *value ? value : "";
}

VehicleSimResult post_sim(const std::string& path, const nlohmann::json& body) {
    const std::string base = sim_base_url();
    if (base.empty()) return {"SIMULATOR_UNAVAILABLE", "AEGIS_VEHICLE_SIM_URL_NOT_CONFIGURED"};
    httplib::Client client(base);
    client.set_connection_timeout(3, 0);
    client.set_read_timeout(10, 0);
    auto response = client.Post(path.c_str(), body.dump(), "application/json");
    if (!response) return {"SIMULATOR_UNAVAILABLE", httplib::to_string(response.error())};
    if (response->status < 200 || response->status >= 300) return {"FAILED", "SIMULATOR_HTTP_" + std::to_string(response->status)};
    return {"OK", ""};
}

}

VehicleSimResult VehicleSimClient::install(const std::string& package_path, const std::string& target_version, const std::string& vehicle_id) const {
    auto result = post_sim("/install", {
        {"package_path", package_path},
        {"target_version", target_version},
        {"vehicle_id", vehicle_id},
    });
    if (result.status == "OK") result.status = "INSTALLED";
    return result;
}

VehicleSimResult VehicleSimClient::lock_unlock(const std::string& vehicle_id, const std::string& action) const {
    auto result = post_sim("/door/" + action, {
        {"vehicle_id", vehicle_id},
        {"action", action},
    });
    if (result.status == "OK") result.status = action == "unlock" ? "UNLOCKED" : "LOCKED";
    return result;
}

}
