#pragma once

// consumption_store.hpp - RM2-08D durable, crash-safe, dependency-free local
// persistent store for the offline Digital Key ConsumptionLedger.
//
// SCOPE: RM2-08C delivered the Verifier + the in-memory ConsumptionLedger
// interface (plain struct) + GatewayReceipt producer-side. This card (08D)
// replaces that in-memory ledger with a durable store so that anti-replay /
// slot-consumption state SURVIVES a gateway process restart or crash: a
// consumed (lease, sequence) and the highest consumed counter are never lost,
// and a replayed / lower counter request is still rejected after reboot (D2 64,
// RM2_P2_SEQUENCING_FULL_CLOSURE 3: "persist consumed state / reject replay").
//
// The store is deliberately dependency-free (no external DB / filesystem lib):
// the offline digital key path must not depend on Cloud API / Redis / MySQL /
// Besu RPC (D2 60). It writes a full ledger snapshot to a file with:
//   * atomic replace (temp file + fsync + rename/MoveFileEx REPLACE_EXISTING)
//     so a crash mid-write never leaves a torn file, and
//   * a SHA-256 integrity footer over the canonical payload so tamper or
//     truncation is DETECTED (load fails closed - it never silently resets the
//     store, which would break replay protection).
//
// The frozen reason codes (protocol contract) are untouched: the pure 8-step
// decision keeps producing ALLOW / DENY exactly as before. Persisting the
// consumption is a separate gating step - if the durable write fails the caller
// must NOT grant the use even if the pure verdict was ALLOW. consume_persist()
// exposes that fail-closed policy via its `persisted` flag.

#include <string>

#include "aegisdrive_gateway/offline_dk_verifier.hpp"

namespace aegisdrive {
namespace offline {

// Format version: bump on any incompatible on-disk format change (fail-closed
// on version drift, never guess).
constexpr int kConsumptionStoreVersion = 1;

// Result of a load attempt.
struct LoadResult {
    bool ok = false;              // false = corrupt / tampered / io error
    std::string error;            // human-readable reason (diagnostics only)
    ConsumptionLedger ledger;     // valid iff ok
};

// File-based, atomic, crash-safe persistent store for a ConsumptionLedger.
class ConsumptionStore {
 public:
    // store_path: where the durable snapshot lives (e.g. a gateway data dir).
    explicit ConsumptionStore(std::string store_path);

    // Load the ledger.
    //   * file absent -> ok=true with an EMPTY ledger (fresh gateway; nothing
    //     consumed yet is not an error).
    //   * file present and valid -> ok=true, ledger reconstructed.
    //   * file present but corrupt / tampered / truncated / version drift /
    //     io error -> ok=false (FAIL-CLOSED: caller must not continue consuming
    //     with an ambiguous store, because that would silently allow replays).
    LoadResult load() const;

    // Atomically persist a full ledger snapshot. Returns false if the durable
    // write could not be completed (in which case the in-memory state must NOT
    // be treated as committed).
    bool save(const ConsumptionLedger& ledger);

    const std::string& path() const { return path_; }

 private:
    std::string path_;

    // Build the canonical payload bytes for the given ledger (the region that
    // the integrity footer covers). Deterministic and ordering-stable.
    std::string canonical_payload(const ConsumptionLedger& ledger) const;
};

// Outcome of consuming an offline use request WITH durable persistence.
struct ConsumeOutcome {
    Verdict verdict;              // the frozen pure decision (ALLOW / reason)
    bool persisted = false;       // true iff an ALLOW was durably persisted
    ConsumptionLedger persisted_ledger;  // the snapshot that was persisted
};

// Verify an offline use request and, on ALLOW, mark the slot consumed and
// atomically persist it. FAIL-CLOSED: if the durable save fails, verdict.allow
// is forced to false and `persisted=false` - the use is NOT granted even though
// the pure 8-step decision would have said ALLOW (granting without durable
// anti-replay state would permit replay in an ambiguous store).
//
// The frozen reason-code contract is preserved: when the pure decision fails it
// returns that exact frozen reason; the persistence-failure case is reported via
// `persisted=false` (application-level, NOT a new protocol reason code).
ConsumeOutcome consume_persist(ConsumptionStore& store,
                               const OfflineDkVerifier& verifier,
                               const OfflineLease& lease,
                               const OfflineUseRequest& req,
                               std::int64_t now_unix);

}  // namespace offline
}  // namespace aegisdrive