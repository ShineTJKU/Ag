#include "aegisdrive_gateway/offline_dk_receipt.hpp"

#include "aegisdrive_gateway/ecdsa_p256_verify.hpp"
#include "aegisdrive_gateway/hash_utils.hpp"

#include <sstream>

// offline_dk_receipt.cpp - Dual receipt (GatewayReceipt RM2-08C +
// DeviceReceipt + pair_receipts RM2-08E).

namespace aegisdrive {
namespace offline {

// ---- GatewayReceipt (RM2-08C producer) ---- //

std::string gateway_receipt_canonical(const std::string& gateway_id,
                                      const OfflineLease& lease,
                                      const OfflineUseRequest& req,
                                      const Verdict& verdict) {
    std::string status = verdict.allow ? "ALLOW" : verdict.reason_code;
    return std::string("AEGIS-GATEWAY-RECEIPT\n") +
        gateway_id + "\x1f" + lease.lease_id + "\x1f" +
        req.device_id + "\x1f" + req.vehicle_id + "\x1f" +
        req.action + "\x1f" + std::to_string(req.sequence_no) + "\x1f" +
        std::to_string(req.counter) + "\x1f" + status + "\x1f" +
        std::to_string(verdict.verified_at_unix);
}

GatewayReceipt generate_gateway_receipt(const std::string& gateway_id,
                                        const OfflineLease& lease,
                                        const OfflineUseRequest& req,
                                        const Verdict& verdict) {
    GatewayReceipt rc;
    rc.gateway_id = gateway_id;
    rc.lease_id = lease.lease_id;
    rc.device_id = req.device_id;
    rc.vehicle_id = req.vehicle_id;
    rc.action = req.action;
    rc.sequence_no = req.sequence_no;
    rc.counter = req.counter;
    rc.allow = verdict.allow;
    rc.status = verdict.allow ? "ALLOW" : verdict.reason_code;
    rc.verified_at_unix = verdict.verified_at_unix;
    std::string canon = gateway_receipt_canonical(gateway_id, lease, req, verdict);
    rc.receipt_digest = sha256_hex(canon);
    rc.receipt_id = "GA-" + rc.receipt_digest.substr(0, 16);
    return rc;
}

static std::string gateway_receipt_canonical_from_struct(const GatewayReceipt& g) {
    return std::string("AEGIS-GATEWAY-RECEIPT\n") +
        g.gateway_id + "\x1f" + g.lease_id + "\x1f" +
        g.device_id + "\x1f" + g.vehicle_id + "\x1f" +
        g.action + "\x1f" + std::to_string(g.sequence_no) + "\x1f" +
        std::to_string(g.counter) + "\x1f" + g.status + "\x1f" +
        std::to_string(g.verified_at_unix);
}
// ---- DeviceReceipt (RM2-08E) ---- //

static std::string json_escape_ascii(const std::string& s) {
    std::string out;
    for (char c : s) {
        if (c == '"')      out += "\\\"";
        else if (c == '\\') out += "\\\\";
        else               out += c;
    }
    return out;
}

std::string device_receipt_canonical_json(const DeviceReceipt& rc) {
    std::ostringstream os;
    os << "{\"receipt_id\":\"" << json_escape_ascii(rc.receipt_id) << "\""
       << ",\"device_id\":\"" << json_escape_ascii(rc.device_id) << "\""
       << ",\"lease_id\":\"" << json_escape_ascii(rc.lease_id) << "\""
       << ",\"vehicle_id\":\"" << json_escape_ascii(rc.vehicle_id) << "\""
       << ",\"gateway_id\":\"" << json_escape_ascii(rc.gateway_id) << "\""
       << ",\"action\":\"" << json_escape_ascii(rc.action) << "\""
       << ",\"sequence_no\":" << rc.sequence_no
       << ",\"counter\":" << rc.counter
       << ",\"status\":\"" << json_escape_ascii(rc.status) << "\""
       << ",\"verified_at_unix\":" << rc.verified_at_unix
       << "}";
    return os.str();
}
std::string device_receipt_digest_hex(const DeviceReceipt& rc) {
    std::string canon = device_receipt_canonical_json(rc);
    std::vector<unsigned char> d = sha256_bytes(canon);
    std::string hex;
    const char* h = "0123456789abcdef";
    for (unsigned char b : d) {
        hex.push_back(h[(b >> 4) & 0xf]);
        hex.push_back(h[b & 0xf]);
    }
    return hex;
}

bool verify_device_receipt(const DevicePublicKey& device_pub,
                           const DeviceReceipt& rc) {
    if (!device_pub.present || rc.signature.empty()) {
        return false;
    }
    std::vector<unsigned char> digest = sha256_bytes(device_receipt_canonical_json(rc));
    if (digest.size() != 32) {
        return false;
    }
    return verify_low_s_ecdsa_p256(digest.data(),
                                   device_pub.x.data(), device_pub.y.data(),
                                   rc.signature);
}

bool device_gateway_facts_agree(const DeviceReceipt& device,
                                const GatewayReceipt& gateway) {
    return device.lease_id == gateway.lease_id &&
        device.device_id == gateway.device_id &&
        device.vehicle_id == gateway.vehicle_id &&
        device.gateway_id == gateway.gateway_id &&
        device.action == gateway.action &&
        device.sequence_no == gateway.sequence_no &&
        device.counter == gateway.counter &&
        device.status == gateway.status;
}

std::string pair_receipts(const DevicePublicKey& device_pub,
                          const DeviceReceipt& device,
                          const GatewayReceipt& gateway) {
    if (!verify_device_receipt(device_pub, device)) {
        return kPairDeviceBad;
    }
    std::string gw_canon = gateway_receipt_canonical_from_struct(gateway);
    if (sha256_hex(gw_canon) != gateway.receipt_digest) {
        return kPairGatewayBad;
    }
    if (!device_gateway_facts_agree(device, gateway)) {
        return kPairMismatched;
    }
    return kPairMatched;
}

}  // namespace offline
}  // namespace aegisdrive