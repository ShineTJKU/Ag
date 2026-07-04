#include "aegisdrive_gateway/v2x_runtime_client.hpp"

namespace aegisdrive {

nlohmann::json V2XRuntimeClient::readonly_summary() const {
    return {{"runtime", "vehicle-simulator"}, {"mode", "gateway-confirms-trust"}};
}

}
