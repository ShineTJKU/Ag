#pragma once

#include "../third_party/json.hpp"
#include "simulator_client.hpp"

namespace aegisdrive {

class OtaRuntimeClient {
public:
    SimulatorClientResult install(const nlohmann::json& payload) const;
};

}
