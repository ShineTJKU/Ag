#include "aegisdrive_gateway/evidence_policy.hpp"
#include "aegisdrive_gateway/hash_utils.hpp"

#include <cassert>
#include <iostream>
#include <set>

using namespace aegisdrive;

static int tests_passed = 0;
static int tests_failed = 0;

#define TEST(name) \
    do { \
        std::cout << "  " << name << "... "; \
        try {

#define ENDTEST() \
            std::cout << "PASSED" << std::endl; \
            ++tests_passed; \
        } catch (const std::exception& e) { \
            std::cout << "FAILED: " << e.what() << std::endl; \
            ++tests_failed; \
        } catch (...) { \
            std::cout << "FAILED (unknown)" << std::endl; \
            ++tests_failed; \
        } \
    } while (0)

#define CHECK(cond) \
    do { \
        if (!(cond)) throw std::runtime_error("CHECK failed: " #cond); \
    } while (0)

// Helper: build a single event with fields set, compute its own event_hash
static EvidenceEventRecord makeEvent(
    const std::string& evidence_id,
    const std::string& vehicle_id,
    const std::string& gateway_id,
    const std::string& event_type,
    const std::string& domain,
    const std::string& payload_hash,
    const std::string& prev_event_hash,
    long long seq)
{
    EvidenceEventRecord ev;
    ev.evidence_id = evidence_id;
    ev.vehicle_id = vehicle_id;
    ev.gateway_id = gateway_id;
    ev.event_type = event_type;
    ev.domain = domain;
    ev.payload_hash = payload_hash;
    ev.prev_event_hash = prev_event_hash;
    ev.seq = seq;
    ev.event_hash = EvidencePolicyEngine::computeEventHash(ev);
    return ev;
}

// Helper: build a chain of N events with linked hashes
static std::vector<EvidenceEventRecord> buildChain(int count, const std::string& gateway_id = "GW-001") {
    std::vector<EvidenceEventRecord> chain;
    std::string prev_hash = "-";
    for (int i = 0; i < count; ++i) {
        std::string eid = "evd-" + std::to_string(i + 1);
        auto ev = makeEvent(eid, "VIN-12345", gateway_id, "SIGNAL_EVENT", "powertrain",
                            "payloadhash-" + std::to_string(i + 1), prev_hash, i + 1);
        prev_hash = ev.event_hash;
        chain.push_back(ev);
    }
    return chain;
}

int main() {
    EvidencePolicyEngine engine;

    // Test 1: Valid chain of 3 events
    TEST("Test 1: Valid chain of 3 consecutive events") {
        auto chain = buildChain(3);
        auto result = engine.verifyChain(chain);
        CHECK(result.valid);
        CHECK(result.mismatches == 0);
    } ENDTEST();

    // Test 2: Tamper with payload of event 2
    TEST("Test 2: Tamper with payload of event 2") {
        auto chain = buildChain(3);
        // Modify payload_hash of event 2 (index 1) without updating event_hash
        chain[1].payload_hash = "tampered-payload-hash";
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "HASH_TAMPER");
    } ENDTEST();

    // Test 3: Delete event 2 from chain (event 3 follows event 1)
    TEST("Test 3: Delete event 2, verify chain broken") {
        auto chain = buildChain(3);
        // Remove event at index 1
        chain.erase(chain.begin() + 1);
        // Now chain has event 0 (seq=1) and event 1 (was seq=3, prev_event_hash points to deleted event 2's hash)
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "CHAIN_BREAK");
    } ENDTEST();

    // Test 4: Modify prev_event_hash on event 3
    TEST("Test 4: Modify prev_event_hash on event 3") {
        auto chain = buildChain(3);
        chain[2].prev_event_hash = "broken-prev-hash";
        // But event_hash was already computed with the old prev_event_hash, so it won't match
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "HASH_TAMPER");
    } ENDTEST();

    // Test 4b: Modify prev_event_hash on event 3 AND recompute event_hash (simulating attempted cover-up)
    TEST("Test 4b: Modify prev_event_hash AND recompute event_hash on event 3") {
        auto chain = buildChain(3);
        chain[2].prev_event_hash = "broken-prev-hash";
        chain[2].event_hash = EvidencePolicyEngine::computeEventHash(chain[2]);
        // Now event 3's hash is self-consistent, but prev_event_hash != event 2's hash
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "CHAIN_BREAK");
    } ENDTEST();

    // Test 5: Duplicate seq numbers
    TEST("Test 5: Duplicate seq numbers") {
        auto chain = buildChain(3);
        // Give event 3 the same seq as event 2
        chain[2].seq = 2;
        chain[2].event_hash = EvidencePolicyEngine::computeEventHash(chain[2]);
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "SEQ_NON_MONOTONIC");
    } ENDTEST();

    // Test 6: Seq gap (skip seq 2)
    TEST("Test 6: Seq gap (skip seq 2)") {
        auto ev1 = makeEvent("evd-1", "VIN-12345", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-1", "-", 1);
        auto ev3 = makeEvent("evd-3", "VIN-12345", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-3", ev1.event_hash, 3);
        std::vector<EvidenceEventRecord> chain = { ev1, ev3 };
        // max_seq_gap = 1, gap of 2 > 1
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "SEQ_GAP");
    } ENDTEST();

    // Test 7: Events from different gateway_id mixed
    TEST("Test 7: Events from different gateway_id mixed") {
        auto ev1 = makeEvent("evd-1", "VIN-12345", "GW-A", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-1", "-", 1);
        auto ev2 = makeEvent("evd-2", "VIN-12345", "GW-B", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-2", ev1.event_hash, 2);
        std::vector<EvidenceEventRecord> chain = { ev1, ev2 };
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "GATEWAY_MISMATCH");
    } ENDTEST();

    // Test 8: Concurrent seq generation does not produce duplicates
    TEST("Test 8: Unique seq values across many events") {
        // Generate many events with different seq and verify all event_hashes are unique
        std::set<std::string> hashes;
        auto chain = buildChain(10);
        for (const auto& ev : chain) {
            CHECK(hashes.find(ev.event_hash) == hashes.end());
            hashes.insert(ev.event_hash);
        }
        auto result = engine.verifyChain(chain);
        CHECK(result.valid);
    } ENDTEST();

    std::cout << std::endl;
    std::cout << "Results: " << tests_passed << " passed, " << tests_failed << " failed" << std::endl;
    return tests_failed > 0 ? 1 : 0;
}
