#include "aegisdrive_gateway/evidence_policy.hpp"
#include "aegisdrive_gateway/hash_utils.hpp"

#include <cassert>
#include <iostream>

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

int main() {
    EvidencePolicyEngine engine;
    EvidencePolicyEngine engine_lenient(EvidencePolicyConfig{1, false, false, false, false, false});

    // Test: Payload hash computation
    TEST("Compute payload hash from JSON") {
        std::string payload = R"({"speed":120,"rpm":4500})";
        std::string hash = EvidencePolicyEngine::computePayloadHash(payload);
        CHECK(!hash.empty());
        CHECK(hash.length() == 64); // SHA256 hex is 64 chars

        // Same input = same hash
        std::string hash2 = EvidencePolicyEngine::computePayloadHash(payload);
        CHECK(hash == hash2);

        // Different input = different hash
        std::string hash3 = EvidencePolicyEngine::computePayloadHash(R"({"speed":121})");
        CHECK(hash != hash3);
    } ENDTEST();

    // Test: Event hash computation
    TEST("Compute event hash is deterministic") {
        auto ev = makeEvent("evd-test", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                            "payloadhash", "-", 1);
        std::string h1 = EvidencePolicyEngine::computeEventHash(ev);
        std::string h2 = EvidencePolicyEngine::computeEventHash(ev);
        CHECK(h1 == h2);
        CHECK(!h1.empty());
        CHECK(h1.length() == 64);
    } ENDTEST();

    // Test: Event hash changes when fields change
    TEST("Event hash changes when fields change") {
        auto ev1 = makeEvent("evd-1", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-1", "-", 1);
        auto ev2 = makeEvent("evd-1", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-2", "-", 1);
        CHECK(ev1.event_hash != ev2.event_hash);
    } ENDTEST();

    // Test: Duplicate payload detection
    TEST("Duplicate payload detection") {
        std::vector<std::string> existing = { "hash-a", "hash-b", "hash-c" };
        CHECK(engine.isDuplicatePayload("hash-b", existing));
        CHECK(!engine.isDuplicatePayload("hash-d", existing));
        CHECK(!engine.isDuplicatePayload("hash-a", {}));
    } ENDTEST();

    // Test: Chain verification with valid chain
    TEST("Chain verification - valid chain") {
        auto ev1 = makeEvent("evd-1", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-1", "-", 1);
        auto ev2 = makeEvent("evd-2", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-2", ev1.event_hash, 2);
        auto ev3 = makeEvent("evd-3", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-3", ev2.event_hash, 3);

        std::vector<EvidenceEventRecord> chain = { ev1, ev2, ev3 };
        auto result = engine.verifyChain(chain);
        CHECK(result.valid);
        CHECK(result.mismatches == 0);
    } ENDTEST();

    // Test: Chain verification with tampered chain (hash tamper)
    TEST("Chain verification - tampered event hash") {
        auto ev1 = makeEvent("evd-1", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-1", "-", 1);
        auto ev2 = makeEvent("evd-2", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-2", ev1.event_hash, 2);
        auto ev3 = makeEvent("evd-3", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-3", ev2.event_hash, 3);

        // Tamper: modify payload_hash of event 2 without updating event_hash
        ev2.payload_hash = "tampered";
        std::vector<EvidenceEventRecord> chain = { ev1, ev2, ev3 };
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "HASH_TAMPER");
    } ENDTEST();

    // Test: Chain verification - broken prev_event_hash link
    TEST("Chain verification - broken prev_event_hash link") {
        auto ev1 = makeEvent("evd-1", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-1", "-", 1);
        auto ev2 = makeEvent("evd-2", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-2", "broken-link", 2);

        std::vector<EvidenceEventRecord> chain = { ev1, ev2 };
        auto result = engine.verifyChain(chain);
        CHECK(!result.valid);
        CHECK(result.reason_code == "CHAIN_BREAK");
    } ENDTEST();

    // Test: verifyEventHash on a valid event
    TEST("verifyEventHash - valid event") {
        auto ev = makeEvent("evd-test", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                            "payloadhash", "-", 1);
        auto result = engine.verifyEventHash(ev);
        CHECK(result.valid);
    } ENDTEST();

    // Test: verifyEventHash on a tampered event
    TEST("verifyEventHash - tampered event") {
        auto ev = makeEvent("evd-test", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                            "payloadhash", "-", 1);
        ev.payload_hash = "tampered";
        auto result = engine.verifyEventHash(ev);
        CHECK(!result.valid);
        CHECK(result.reason_code == "HASH_MISMATCH");
    } ENDTEST();

    // Test: Chain verification with lenient config (all checks off)
    TEST("Chain verification - lenient config accepts tampered chain") {
        auto ev1 = makeEvent("evd-1", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-1", "-", 1);
        auto ev2 = makeEvent("evd-2", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                             "payloadhash-2", "broken-link", 2);

        std::vector<EvidenceEventRecord> chain = { ev1, ev2 };
        auto result = engine_lenient.verifyChain(chain);
        CHECK(result.valid);
    } ENDTEST();

    // Test: Empty chain is valid
    TEST("Chain verification - empty chain is valid") {
        std::vector<EvidenceEventRecord> empty;
        auto result = engine.verifyChain(empty);
        CHECK(result.valid);
        CHECK(result.mismatches == 0);
    } ENDTEST();

    // Test: Single event chain is valid
    TEST("Chain verification - single event") {
        auto ev = makeEvent("evd-solo", "VIN-001", "GW-001", "SIGNAL_EVENT", "powertrain",
                            "payloadhash", "-", 1);
        std::vector<EvidenceEventRecord> chain = { ev };
        auto result = engine.verifyChain(chain);
        CHECK(result.valid);
    } ENDTEST();

    std::cout << std::endl;
    std::cout << "Results: " << tests_passed << " passed, " << tests_failed << " failed" << std::endl;
    return tests_failed > 0 ? 1 : 0;
}
