#include "aegisdrive_gateway/message_envelope.hpp"

#include <atomic>
#include <chrono>
#include <cstdlib>
#include <sstream>

#include "aegisdrive_gateway/hash_utils.hpp"

namespace aegisdrive {
namespace {

std::atomic<long long> seq_counter{0};

long long unix_seconds() {
    using clock = std::chrono::system_clock;
    return static_cast<long long>(clock::to_time_t(clock::now()));
}

long long next_seq() {
    return seq_counter.fetch_add(1) + 1;
}

std::string fallback_id(const std::string& prefix, const std::string& seed) {
    std::ostringstream stream;
    stream << prefix << "-" << unix_seconds() << "-" << next_seq() << "-" << sha256_hex(seed).substr(0, 12);
    return stream.str();
}

std::string env_or(const char* key, const std::string& fallback) {
    const char* value = std::getenv(key);
    return value && *value ? value : fallback;
}

} // namespace

nlohmann::json build_vehicle_envelope(const VehicleEnvelopeInput& input, const std::string& hmac_secret) {
    const std::string compact_payload = input.payload.dump();
    const std::string payload_hash = "sha256:" + sha256_hex(compact_payload);
    const long long seq = next_seq();
    const long long timestamp = unix_seconds();
    const std::string flow_id = input.flow_id.empty() ? fallback_id("flow", compact_payload) : input.flow_id;
    const std::string request_id = input.request_id.empty() ? fallback_id("req", compact_payload) : input.request_id;
    const std::string correlation_id = input.correlation_id.empty() ? flow_id : input.correlation_id;
    const std::string boot_id = input.boot_id.empty() ? env_or("AEGIS_GATEWAY_BOOT_ID", "gateway-boot-local") : input.boot_id;
    const std::string key_version = input.key_version.empty() ? env_or("INGRESS_HMAC_KEY_VERSION", "kv-1") : input.key_version;
    const std::string policy_version = input.policy_version.empty() ? "aegisdrive-vehicle-ingress-v1" : input.policy_version;
    const std::string message_id = fallback_id("msg", request_id + compact_payload);
    const std::string idempotency_key = fallback_id("idem", message_id + input.event_type);
    const std::string nonce = fallback_id("nonce", message_id + std::to_string(timestamp));

    const std::string signing_base =
        std::string("aegisdrive.vehicle.v1") + "|" +
        message_id + "|" +
        idempotency_key + "|" +
        flow_id + "|" +
        request_id + "|" +
        correlation_id + "|" +
        input.vehicle_id + "|" +
        input.gateway_id + "|" +
        std::to_string(seq) + "|" +
        nonce + "|" +
        std::to_string(timestamp) + "|" +
        input.event_type + "|" +
        payload_hash + "|" +
        key_version;

    return {
        {"envelope_version", "aegisdrive.vehicle.v1"},
        {"message_id", message_id},
        {"idempotency_key", idempotency_key},
        {"flow_id", flow_id},
        {"request_id", request_id},
        {"correlation_id", correlation_id},
        {"vehicle_id", input.vehicle_id},
        {"gateway_id", input.gateway_id},
        {"boot_id", boot_id},
        {"seq", seq},
        {"nonce", nonce},
        {"timestamp", timestamp},
        {"event_type", input.event_type},
        {"payload_hash", payload_hash},
        {"signature", "hmac-sha256:" + hmac_sha256_hex(hmac_secret, signing_base)},
        {"key_version", key_version},
        {"policy_version", policy_version},
        {"payload", input.payload},
    };
}

}
