#pragma once

// offline_dk_receipt.hpp - Dual receipt (GatewayReceipt + DeviceReceipt) for
// the C++ Gateway Offline Digital Key verifier (RM2-08C + RM2-08E).
//
// GatewayReceipt (RM2-08C): minted by the Gateway after an ALLOW/DENY, canonically
// capturing the offline decision facts so the online settlement path and the
// dual-receipt reconciliation (RM2-08E/08F) can verify the offline use.
//
// DeviceReceipt (RM2-08E): the device's OWN signed receipt over the offline-use
// facts (D2 65, RTM R610). The device signs a canonical SHA-256 digest with its
// low-S ECDSA-P256 key; a verifier (GO reference or this C++ Gateway) checks it
// with the device public key. pair_receipts cross-verifies a DeviceReceipt against
// the GatewayReceipt for the SAME use and reports MATCHED / MISMATCHED — the
// reconciliation seed that must NOT auto-SETTLED_SUCCESS on conflict (D2 65).
//
// SCOPE BOUNDARY: this module (08E) delivers the dual-receipt model + verification
// + pairing verdict. The reconnect reconciliation WORKER that persists
// DISPUTED/RECONCILED sync state is RM2-08F; the full offline E2E + Settlement
// is RM2-08H. This module does not claim those.

#include <string>
#include <vector>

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

// DeviceReceipt — the device's signed receipt confirming it was granted/used an
// offline slot. The device signs the canonical digest (D2 65) with its low-S
// ECDSA-P256 key; the Gateway (which holds only the device PUBLIC key) verifies
// it via verify_device_receipt.
struct DeviceReceipt {
    std::string receipt_id;
    std::string device_id;
    std::string lease_id;
    std::string vehicle_id;
    std::string gateway_id;
    std::string action;
    std::uint32_t sequence_no;
    std::uint64_t counter;
    std::string status;          // "ALLOW" or the frozen reason code
    std::int64_t verified_at_unix;
    std::vector<unsigned char> signature;  // DER low-S ECDSA-P256, device-signed
};

// Dual-receipt pairing reason codes (reconciliation seed — RM2-08F).
const char kPairMatched[]    = "RECEIPT_PAIR_MATCHED";
const char kPairMismatched[] = "RECEIPT_PAIR_MISMATCHED";
const char kPairGatewayBad[] = "RECEIPT_PAIR_GATEWAY_BAD";
const char kPairDeviceBad[]  = "RECEIPT_PAIR_DEVICE_BAD";

// Mint a GatewayReceipt for a fixed decision (RM2-08C producer side).
// `digest` is a SHA-256 (hex) over a canonical string joining the decision facts
// with platform-neutral separators, so it is reproducible.
GatewayReceipt generate_gateway_receipt(const std::string& gateway_id,
                                        const OfflineLease& lease,
                                        const OfflineUseRequest& req,
                                        const Verdict& verdict);

// Canonical digest-input string for a GatewayReceipt (exposed for auditing).
std::string gateway_receipt_canonical(const std::string& gateway_id,
                                      const OfflineLease& lease,
                                      const OfflineUseRequest& req,
                                      const Verdict& verdict);

// Canonical JSON string a device signs to mint a DeviceReceipt (RM2-08E, D2 65).
// Built byte-for-byte to match the Go reference DeviceReceiptSigningDigest so
// C++ and Go produce THE SAME sha-256 for the same receipt fields.
std::string device_receipt_canonical_json(const DeviceReceipt& rc);

// The canonical 32-byte SHA-256 signing digest a device signs (hex string form,
// lower-case hex, useful for conformance logging).
std::string device_receipt_digest_hex(const DeviceReceipt& rc);

// Verify a device-signed DeviceReceipt. Enforces the same strict posture as the
// offline request signature: P-256 allowlist, low-S mandatory, high-S DENY, r,s
// in (0,n). Returns false on any malformed input (fail-closed). The public key
// is the device key the Gateway resolves locally (never the Cloud API offline).
bool verify_device_receipt(const DevicePublicKey& device_pub,
                           const DeviceReceipt& rc);

// Cross-check a DeviceReceipt against a GatewayReceipt for the SAME use
// (RM2-08E, D2 65 / R610). Re-verifies the gateway receipt digest integrity,
// verifies the device signature, then checks the actionable facts agree.
// Returns kPairMatched / kPairMismatched / kPairDeviceBad / kPairGatewayBad —
// the reconciliation seed (never auto success on conflict).
std::string pair_receipts(const DevicePublicKey& device_pub,
                          const DeviceReceipt& device,
                          const GatewayReceipt& gateway);

// Facts of a DeviceReceipt and GatewayReceipt that must all agree to reconcile.
bool device_gateway_facts_agree(const DeviceReceipt& device,
                                const GatewayReceipt& gateway);

}  // namespace offline
}  // namespace aegisdrive