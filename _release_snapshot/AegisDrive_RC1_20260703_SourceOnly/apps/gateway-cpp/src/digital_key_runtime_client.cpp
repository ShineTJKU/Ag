#include "aegisdrive_gateway/digital_key_runtime_client.hpp"

namespace aegisdrive {

nlohmann::json DigitalKeyRuntimeClient::readonly_summary() const {
    return {{"runtime", "vehicle-simulator"}, {"mode", "gateway-evaluates-simulator-mutates"}};
}

}
