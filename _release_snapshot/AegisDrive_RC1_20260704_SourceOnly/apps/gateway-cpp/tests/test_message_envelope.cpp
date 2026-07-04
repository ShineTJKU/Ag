#include "aegisdrive_gateway/hash_utils.hpp"
#include "aegisdrive_gateway/message_envelope.hpp"

#include <iostream>

using namespace aegisdrive;

int main() {
    const auto hmac = hmac_sha256_hex("key", "The quick brown fox jumps over the lazy dog");
    if (hmac != "f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8") {
        std::cerr << "unexpected hmac: " << hmac << "\n";
        return 1;
    }

    VehicleEnvelopeInput input;
    input.event_type = "OTA_INSTALL_RESULT";
    input.vehicle_id = "VEHICLE_001";
    input.gateway_id = "GATEWAY_001";
    input.flow_id = "flow-test";
    input.request_id = "req-test";
    input.correlation_id = "corr-test";
    input.key_version = "kv-1";
    input.policy_version = "aegisdrive-vehicle-ingress-v1";
    input.payload = {{"release_id", "REL-001"}, {"install_status", "INSTALL_SUCCESS"}};

    const auto envelope = build_vehicle_envelope(input, "secret");
    if (envelope.value("envelope_version", "") != "aegisdrive.vehicle.v1") return 2;
    if (envelope.value("event_type", "") != "OTA_INSTALL_RESULT") return 3;
    if (envelope.value("vehicle_id", "") != "VEHICLE_001") return 4;
    if (envelope.value("gateway_id", "") != "GATEWAY_001") return 5;
    if (envelope.value("payload_hash", "").rfind("sha256:", 0) != 0) return 6;
    if (envelope.value("signature", "").rfind("hmac-sha256:", 0) != 0) return 7;
    if (!envelope.contains("seq") || envelope.value("seq", 0LL) <= 0) return 8;
    return 0;
}
