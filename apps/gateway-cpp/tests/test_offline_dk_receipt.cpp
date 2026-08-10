#include "aegisdrive_gateway/offline_dk_receipt.hpp"

#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

// test_offline_dk_receipt.cpp - RM2-08C GatewayReceipt generation tests.

namespace {

void expect(bool cond, const std::string& msg) {
    if (!cond) throw std::runtime_error("ASSERT FAIL: " + msg);
}

std::vector<unsigned char> unhex(const std::string& s) {
    auto nib = [](char c) {
        if (c >= '0' && c <= '9') return (unsigned char)(c - '0');
        if (c >= 'a' && c <= 'f') return (unsigned char)(c - 'a' + 10);
        if (c >= 'A' && c <= 'F') return (unsigned char)(c - 'A' + 10);
        return (unsigned char)0;
    };
    std::vector<unsigned char> out;
    for (std::size_t i = 0; i + 1 < s.size(); i += 2)
        out.push_back((unsigned char)((nib(s[i]) << 4) | nib(s[i + 1])));
    return out;
}

}  // namespace

int main() {
    try {
        using namespace aegisdrive::offline;
        OfflineLease l;
        l.lease_id = "L-08C-7";
        l.device_id = "DEV-7";
        l.vehicle_id = "VEH-7";
        l.gateway_id = "GW-7";
        l.status = "ACTIVE";
        OfflineUseRequest req;
        req.lease_id = "L-08C-7";
        req.device_id = "DEV-7";
        req.vehicle_id = "VEH-7";
        req.gateway_id = "GW-7";
        req.action = "UNLOCK";
        req.sequence_no = 2;
        req.counter = 3;
        // Denied verdict
        Verdict deny;
        deny.allow = false;
        deny.reason_code = kReasonCounterRollback;
        deny.lease_id = "L-08C-7";
        deny.verified_at_unix = 1786363200;
        GatewayReceipt rc = generate_gateway_receipt("GW-7", l, req, deny);
        expect(rc.gateway_id == "GW-7", "receipt gateway");
        expect(rc.lease_id == "L-08C-7", "receipt lease");
        expect(rc.action == "UNLOCK", "receipt action");
        expect(rc.sequence_no == 2, "receipt seq");
        expect(rc.counter == 3, "receipt counter");
        expect(!rc.allow, "receipt deny");
        expect(rc.status == std::string(kReasonCounterRollback), "receipt status deny code");
        expect(rc.receipt_digest.size() == 64, "receipt digest length");

        // Determinism: same facts -> same receipt_id and digest.
        GatewayReceipt rc2 = generate_gateway_receipt("GW-7", l, req, deny);
        expect(rc.receipt_id == rc2.receipt_id, "receipt deterministic id");
        expect(rc.receipt_digest == rc2.receipt_digest, "receipt deterministic digest");

        // Changed counter -> different digest (slot consumption changes the receipt).
        OfflineUseRequest req2 = req;
        req2.counter = 4;
        GatewayReceipt rc3 = generate_gateway_receipt("GW-7", l, req2, deny);
        expect(rc3.receipt_digest != rc.receipt_digest, "receipt changes with counter");

        // Canonical string exposed (auditable) - not empty and stable.
        std::string canon = gateway_receipt_canonical("GW-7", l, req, deny);
        expect(canon.find("AEGIS-GATEWAY-RECEIPT") != std::string::npos, "canonical header");

        // An ALLOW receipt carries status ALLOW.
        Verdict allow;
        allow.allow = true;
        allow.reason_code = kReasonOk;
        allow.lease_id = "L-08C-7";
        allow.verified_at_unix = 1786363200;
        GatewayReceipt rc4 = generate_gateway_receipt("GW-7", l, req, allow);
        expect(rc4.allow, "allow receipt");
        expect(rc4.status == "ALLOW", "allow receipt status");

        std::cout << "PASS test_offline_dk_receipt\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_offline_dk_receipt: " << exc.what() << "\n";
        return 1;
    }
}
