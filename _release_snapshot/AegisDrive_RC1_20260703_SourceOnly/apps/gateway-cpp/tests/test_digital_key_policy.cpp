#include "aegisdrive_gateway/digital_key_policy.hpp"

#include <iostream>
#include <stdexcept>
#include <string>

namespace {

void expect(bool condition, const std::string& message) {
    if (!condition) throw std::runtime_error(message);
}

aegisdrive::DigitalKeyRequest valid_request() {
    return aegisdrive::DigitalKeyRequest{
        "auth-001",
        "ACTIVE",
        "driver-001",
        "driver-001",
        "veh-001",
        "veh-001",
        "gw-001",
        "gw-001",
        "unlock",
        "ACTIVE",
        {"unlock", "lock"},
        900,
        1100,
        false,
    };
}

void expect_deny(aegisdrive::DigitalKeyRequest request, const std::string& reason) {
    aegisdrive::DigitalKeyPolicyEngine engine;
    auto result = engine.evaluate(request, 1000);
    expect(result.decision == "DENY", reason + " must deny");
    expect(result.reason_code == reason, "expected reason " + reason + ", got " + result.reason_code);
}

}

int main() {
    try {
        auto revoked = valid_request();
        revoked.revoked = true;
        expect_deny(revoked, "DIGITAL_KEY_REVOKED");

        auto expired = valid_request();
        expired.valid_until = 999;
        expect_deny(expired, "DIGITAL_KEY_EXPIRED");

        auto wrong_vehicle = valid_request();
        wrong_vehicle.expected_vehicle_id = "veh-002";
        expect_deny(wrong_vehicle, "VEHICLE_MISMATCH");

        auto wrong_gateway = valid_request();
        wrong_gateway.expected_gateway_id = "gw-002";
        expect_deny(wrong_gateway, "GATEWAY_MISMATCH");

        auto scope_denied = valid_request();
        scope_denied.action = "start_engine";
        expect_deny(scope_denied, "SCOPE_DENIED");

        aegisdrive::DigitalKeyPolicyEngine engine;
        auto allowed = engine.evaluate(valid_request(), 1000);
        expect(allowed.decision == "ALLOW", "valid digital key must allow");
        std::cout << "PASS test_digital_key_policy\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_digital_key_policy: " << exc.what() << "\n";
        return 1;
    }
}
