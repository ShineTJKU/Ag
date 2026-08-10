#include "aegisdrive_gateway/offline_dk_receipt.hpp"

#include "aegisdrive_gateway/hash_utils.hpp"

// offline_dk_receipt.cpp - GatewayReceipt generation (RM2-08C, producer side).

namespace aegisdrive {
namespace offline {

std::string gateway_receipt_canonical(const std::string& gateway_id,
                                      const OfflineLease& lease,
                                      const OfflineUseRequest& req,
                                      const Verdict& verdict) {
    std::string status = verdict.allow ? "ALLOW" : verdict.reason_code;
    // Platform-neutral canonical string (values joined with \x1f unit separators
    // so field boundaries are unambiguous).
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

}  // namespace offline
}  // namespace aegisdrive
