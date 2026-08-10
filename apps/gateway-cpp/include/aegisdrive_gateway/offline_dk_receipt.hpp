#pragma once

// offline_dk_receipt.hpp - GatewayReceipt generation for the C++ Gateway Offline
// Digital Key verifier (RM2-08C).
//
// After an ALLOW the Gateway mints a GatewayReceipt that canonically captures the
// offline decision facts (lease/device/vehicle/action/slot/counter/verdict/digest)
// so the online settlement path and the dual-receipt reconciliation (RM2-08E/08F)
// can verify the offline use. The receipt carries a deterministic SHA-256 digest
// over the exact canonical fields, so two Gateways/verifiers produce byte-identical
// receipts for the same decision facts.
//
// SCOPE BOUNDARY: the DeviceReceipt side and the reconnect reconciliation worker
// that compares the two receipts (DISPUTED vs SETTLED_SUCCESS, D2 65) belong to
// RM2-08E/08F, not this card. This card produces the Gateway side.

#include <string>

#include <cstdint>

#include "aegisdrive_gateway/offline_dk_verifier.hpp"

namespace aegisdrive {
namespace offline {

// GatewayReceipt for an offline Digital Key decision.
struct GatewayReceipt {
    std::string receipt_id;     // deterministic
    std::string gateway_id;
    std::string lease_id;
    std::string device_id;
    std::string vehicle_id;
    std::string action;
    std::uint32_t sequence_no;
    std::uint64_t counter;
    bool allow;
    std::string status;         // reason_code when denied, "ALLOW" when allowed
    std::int64_t verified_at_unix;
    std::string receipt_digest; // hex sha-256 over canonical fields
};

// Mint a GatewayReceipt for a fixed decision. `digest` is a SHA-256 (hex) over a
// canonical string joining the decision facts with platform-neutral separators,
// so it is reproducible. Returns "" digest on internal error (none expected).
GatewayReceipt generate_gateway_receipt(const std::string& gateway_id,
                                        const OfflineLease& lease,
                                        const OfflineUseRequest& req,
                                        const Verdict& verdict);

// Canonical digest input string for a GatewayReceipt (exposed for auditing).
std::string gateway_receipt_canonical(const std::string& gateway_id,
                                      const OfflineLease& lease,
                                      const OfflineUseRequest& req,
                                      const Verdict& verdict);

}  // namespace offline
}  // namespace aegisdrive
