#pragma once

#include <string>

#include "../third_party/json.hpp"

namespace aegisdrive {

struct SimulatorClientResult {
    bool ok = false;
    int http_status = 0;
    std::string error;
    nlohmann::json body = nlohmann::json::object();
};

class SimulatorClient {
public:
    SimulatorClientResult get(const std::string& path) const;
    SimulatorClientResult post(const std::string& path, const nlohmann::json& payload) const;
};

}
