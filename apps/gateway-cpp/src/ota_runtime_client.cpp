#include "aegisdrive_gateway/ota_runtime_client.hpp"

namespace aegisdrive {

SimulatorClientResult OtaRuntimeClient::install(const nlohmann::json& payload) const {
    SimulatorClient simulator;
    return simulator.post("/simulator/ota/install", payload);
}

}
