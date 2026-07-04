#include "aegisdrive_gateway/ingress_client.hpp"

#include <cstdlib>
#include <filesystem>
#include <fstream>

#include "../third_party/httplib.h"

namespace fs = std::filesystem;

namespace aegisdrive {
namespace {

std::string env_or(const char* key, const std::string& fallback) {
    const char* value = std::getenv(key);
    return value && *value ? value : fallback;
}

bool env_enabled(const char* key) {
    const auto value = env_or(key, "");
    return value == "1" || value == "true" || value == "TRUE" || value == "yes" || value == "YES";
}

void append_outbox(const nlohmann::json& envelope, const std::string& error) {
    const auto root = fs::path(env_or("AEGIS_GATEWAY_RUNTIME_DIR", (fs::path("runtime") / "gateway" / "ota").string()));
    const auto path = root / "offline_outbox" / "vehicle_ingress_outbox.ndjson";
    fs::create_directories(path.parent_path());
    std::ofstream stream(path, std::ios::binary | std::ios::app);
    stream << nlohmann::json({{"error", error}, {"envelope", envelope}}).dump() << "\n";
}

} // namespace

IngressClient::IngressClient() {
    base_url_ = env_or("AEGIS_VEHICLE_INGRESS_URL", env_or("VEHICLE_INGRESS_URL", "http://127.0.0.1:8010"));
    hmac_secret_ = env_or("INGRESS_HMAC_SECRET", "");
    enabled_ = env_enabled("VEHICLE_INGRESS_ENABLED") || env_enabled("AEGIS_VEHICLE_INGRESS_ENABLED");
    if (hmac_secret_.empty()) {
        enabled_ = false;
    }
}

bool IngressClient::enabled() const {
    return enabled_;
}

IngressSendResult IngressClient::send(const VehicleEnvelopeInput& input) const {
    IngressSendResult result;
    result.attempted = enabled_;
    if (!enabled_) {
        result.error = "vehicle ingress disabled or INGRESS_HMAC_SECRET missing";
        return result;
    }
    const auto envelope = build_vehicle_envelope(input, hmac_secret_);
    httplib::Client client(base_url_);
    client.set_connection_timeout(2, 0);
    client.set_read_timeout(5, 0);
    client.set_write_timeout(5, 0);
    auto response = client.Post("/vehicle/session/hello", envelope.dump(), "application/json");
    if (!response) {
        result.error = httplib::to_string(response.error());
        append_outbox(envelope, result.error);
        return result;
    }
    result.http_status = response->status;
    result.response_body = response->body;
    result.success = response->status >= 200 && response->status < 300;
    if (!result.success) {
        result.error = "http_" + std::to_string(response->status);
        append_outbox(envelope, result.error);
    }
    return result;
}

}
