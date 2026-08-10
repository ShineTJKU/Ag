#include "aegisdrive_gateway/offline_dk_receipt.hpp"
#include "aegisdrive_gateway/hash_utils.hpp"

#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

// test_offline_dk_receipt.cpp - RM2-08C GatewayReceipt + RM2-08E DeviceReceipt
// + dual-receipt pairing tests (cross-language conformance with the Go reference).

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

        // ---- RM2-08E DeviceReceipt ----

        // Fixed device-receipt vector (the SAME receipt the Go reference
        // TestDeviceReceiptSigningDigestDeterministic freezes). The canonical
        // JSON digest must equal the Go golden ad8b158f... byte-for-byte.
        DeviceReceipt dv;
        dv.receipt_id = "DV-0123456789abcdef";
        dv.device_id = "DEV-E";
        dv.lease_id = "L-08E-1";
        dv.vehicle_id = "VEH-E";
        dv.gateway_id = "GW-E";
        dv.action = "UNLOCK";
        dv.sequence_no = 3;
        dv.counter = 7;
        dv.status = "ALLOW";
        dv.verified_at_unix = 1786363200;
        std::string ddigest = device_receipt_digest_hex(dv);
        expect(ddigest == "ad8b158f4b8e3bec3c85acca4f53497b6ffafced17239084f92cee1527bb50a8",
                "device receipt canonical digest == Go golden ad8b158f...");

        // The captured Go-produced low-S DER signature for this exact receipt +
        // device public key round-trips through the C++ verifier (cross-language
        // conformance): same canonical digest, same strict low-S P-256 verify.
        DevicePublicKey dpk;
        dpk.present = true;
        dpk.x = unhex("cb0ef80c69ae220e2b838062a3764f89fc80cf9064e396d5781567fff8206ff0");
        dpk.y = unhex("4894b59d43eb869f57e656eafef0b15b323120edcb53ca01aec8b1aa075a6530");
        dv.signature = unhex("3045022100e01717663f2ece5913526982c7b389e8a50d7322ae4b5fcdae3a229e0e3dfdc8022072ccbdf88f7e1086ba1e4c82539fae8830c3d0dadeaae55fe1b199f1d1d7cc67");
        expect(verify_device_receipt(dpk, dv), "C++ verifies Go-signed DeviceReceipt");

        // Tampering any signed field invalidates the receipt (fail-closed).
        DeviceReceipt dv_tamper = dv;
        dv_tamper.counter = 8;
        expect(!verify_device_receipt(dpk, dv_tamper), "tampered receipt must not verify");

        // Missing signature / absent public key fail closed.
        DeviceReceipt dv_nosig = dv;
        dv_nosig.signature.clear();
        expect(!verify_device_receipt(dpk, dv_nosig), "no-signature receipt must fail");
        DevicePublicKey dpk_none;
        expect(!verify_device_receipt(dpk_none, dv), "absent device key must fail");

        // ---- RM2-08E dual-receipt pairing (pair_receipts) ----

        // Build a GatewayReceipt for the same use facts as the DeviceReceipt
        // (lease/device/vehicle/gateway/action/sequence/counter/status).
        GatewayReceipt gw_pair = generate_gateway_receipt("GW-E", l, req, allow);
        // Re-point the gateway receipt to the device-receipt facts.
        gw_pair.lease_id = "L-08E-1";
        gw_pair.device_id = "DEV-E";
        gw_pair.vehicle_id = "VEH-E";
        gw_pair.gateway_id = "GW-E";
        gw_pair.action = "UNLOCK";
        gw_pair.sequence_no = dv.sequence_no;
        gw_pair.counter = dv.counter;
        gw_pair.status = dv.status;
        gw_pair.verified_at_unix = dv.verified_at_unix;
        std::string gw_canon2 = "AEGIS-GATEWAY-RECEIPT\n" + gw_pair.gateway_id + "\x1f" + gw_pair.lease_id + "\x1f" + gw_pair.device_id + "\x1f" + gw_pair.vehicle_id + "\x1f" + gw_pair.action + "\x1f" + std::to_string(gw_pair.sequence_no) + "\x1f" + std::to_string(gw_pair.counter) + "\x1f" + gw_pair.status + "\x1f" + std::to_string(gw_pair.verified_at_unix);
        gw_pair.receipt_digest = aegisdrive::sha256_hex(gw_canon2);
        gw_pair.receipt_id = "GA-" + gw_pair.receipt_digest.substr(0, 16);

        // Sign the device side with the fixed device key (Go-produced low-S DER).
        DeviceReceipt dv_pair = dv;  // already carries the valid signature + facts
        expect(pair_receipts(dpk, dv_pair, gw_pair) == std::string(kPairMatched),
               "matching device + gateway receipts pair -> MATCHED");

        // Facts conflict (device says counter 7, gateway says 8) -> MISMATCHED
        // (the DISPUTED seed; never auto success).
        GatewayReceipt gw_conflict = gw_pair;
        gw_conflict.counter = 8;
        std::string gwcc = "AEGIS-GATEWAY-RECEIPT\n" + gw_conflict.gateway_id + "\x1f" + gw_conflict.lease_id + "\x1f" + gw_conflict.device_id + "\x1f" + gw_conflict.vehicle_id + "\x1f" + gw_conflict.action + "\x1f" + std::to_string(gw_conflict.sequence_no) + "\x1f" + std::to_string(gw_conflict.counter) + "\x1f" + gw_conflict.status + "\x1f" + std::to_string(gw_conflict.verified_at_unix);
        gw_conflict.receipt_digest = aegisdrive::sha256_hex(gwcc);
        expect(pair_receipts(dpk, dv_pair, gw_conflict) == std::string(kPairMismatched),
               "facts-conflicted dual receipt -> MISMATCHED");

        // Tampered gateway digest -> PairGatewayBad.
        GatewayReceipt gw_bad = gw_pair;
        gw_bad.receipt_digest = "0";
        expect(pair_receipts(dpk, dv_pair, gw_bad) == std::string(kPairGatewayBad),
               "tampered gateway digest -> PairGatewayBad");

        // Forged/absent device signature -> PairDeviceBad.
        DeviceReceipt dv_bad = dv;
        dv_bad.signature.clear();
        expect(pair_receipts(dpk, dv_bad, gw_pair) == std::string(kPairDeviceBad),
               "bad device signature -> PairDeviceBad");

        std::cout << "PASS test_offline_dk_receipt\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_offline_dk_receipt: " << exc.what() << "\n";
        return 1;
    }
}
