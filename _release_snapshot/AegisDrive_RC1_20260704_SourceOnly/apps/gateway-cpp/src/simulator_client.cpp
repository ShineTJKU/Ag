#include "aegisdrive_gateway/simulator_client.hpp"

#include <cstdlib>

#include "../third_party/httplib.h"

namespace aegisdrive {
namespace {

std::string simulator_url() {
    const char* value = std::getenv("AEGIS_VEHICLE_SIM_URL");
    if (value && *value) return value;
    value = std::getenv("AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL");
    return value && *value ? value : "http://127.0.0.1:8400";
}

}

SimulatorClientResult SimulatorClient::get(const std::string& path) const {
    httplib::Client client(simulator_url());
    client.set_connection_timeout(3, 0);
    client.set_read_timeout(10, 0);
    auto response = client.Get(path.c_str());
    if (!response) {
        return {false, 0, httplib::to_string(response.error()), nlohmann::json::object()};
    }
    SimulatorClientResult result;
    result.http_status = response->status;
    result.ok = response->status >= 200 && response->status < 300;
    try {
        result.body = nlohmann::json::parse(response->body);
    } catch (...) {
        result.body = {{"raw", response->body}};
    }
    if (!result.ok) {
        result.error = "SIMULATOR_HTTP_" + std::to_string(response->status);
    }
    return result;
}

SimulatorClientResult SimulatorClient::post(const std::string& path, const nlohmann::json& payload) const {
    httplib::Client client(simulator_url());
    client.set_connection_timeout(3, 0);
    client.set_read_timeout(10, 0);
    auto response = client.Post(path.c_str(), payload.dump(), "application/json");
    if (!response) {
        return {false, 0, httplib::to_string(response.error()), nlohmann::json::object()};
    }
    SimulatorClientResult result;
    result.http_status = response->status;
    result.ok = response->status >= 200 && response->status < 300;
    try {
        result.body = nlohmann::json::parse(response->body);
    } catch (...) {
        result.body = {{"raw", response->body}};
    }
    if (!result.ok) {
        result.error = "SIMULATOR_HTTP_" + std::to_string(response->status);
    }
    return result;
}

}
