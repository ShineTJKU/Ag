#include "aegisdrive_gateway/v2x_policy.hpp"

#include <cstdlib>
#include <filesystem>
#include <iostream>
#include <stdexcept>
#include <string>

#if defined(_WIN32)
#include <stdlib.h>
#endif

namespace {

void set_env(const std::string& key, const std::string& value) {
#if defined(_WIN32)
    _putenv_s(key.c_str(), value.c_str());
#else
    setenv(key.c_str(), value.c_str(), 1);
#endif
}

void expect(bool condition, const std::string& message) {
    if (!condition) {
        throw std::runtime_error(message);
    }
}

aegisdrive::V2XMessage message(
    const std::string& sender,
    const std::string& hash,
    const std::string& nonce,
    std::time_t timestamp,
    int threshold = 2,
    bool trusted = true,
    bool revoked = false,
    bool ttl_expired = false) {
    return aegisdrive::V2XMessage{
        sender,
        hash,
        nonce,
        timestamp,
        trusted,
        revoked,
        0,
        threshold,
        ttl_expired,
    };
}

std::string pool_path(const std::string& name) {
    const auto dir = std::filesystem::temp_directory_path() / "aegisdrive-v2x-tests";
    std::filesystem::create_directories(dir);
    return (dir / name).string();
}

void test_reject_paths() {
    const std::time_t now = 1000;
    set_env("AEGIS_V2X_CANDIDATE_POOL_PATH", pool_path("reject-paths.json"));
    aegisdrive::V2XPolicyEngine engine;
    engine.clear_candidates();

    auto stale = engine.evaluate(message("sender-a", "hash-stale", "nonce-stale", now - 90), now);
    expect(stale.decision == "REJECTED", "expired timestamp must be rejected");
    expect(stale.reason_code == "FRESHNESS_CHECK_FAILED", "expired timestamp reason mismatch");

    auto untrusted = engine.evaluate(message("sender-b", "hash-untrusted", "nonce-untrusted", now, 2, false), now);
    expect(untrusted.decision == "REJECTED", "untrusted sender must be rejected");
    expect(untrusted.reason_code == "TRUST_SCORE_TOO_LOW", "untrusted reason mismatch");

    auto revoked = engine.evaluate(message("sender-c", "hash-revoked", "nonce-revoked", now, 2, true, true), now);
    expect(revoked.decision == "REJECTED", "revoked sender must be rejected");
    expect(revoked.reason_code == "SUBJECT_REVOKED", "revoked reason mismatch");
}

void test_replay_and_distinct_supporters() {
    const std::time_t now = 2000;
    set_env("AEGIS_V2X_CANDIDATE_POOL_PATH", pool_path("supporters.json"));
    aegisdrive::V2XPolicyEngine engine;
    engine.clear_candidates();

    auto first = engine.evaluate(message("sender-a", "hash-threshold", "nonce-a", now), now);
    expect(first.decision == "CANDIDATE", "first trusted sender should create candidate");

    auto replay = engine.evaluate(message("sender-a", "hash-threshold", "nonce-a", now), now);
    expect(replay.decision == "REJECTED", "same nonce must be rejected");
    expect(replay.reason_code == "REPLAY_ATTACK_DETECTED", "replay reason mismatch");

    auto same_sender = engine.evaluate(message("sender-a", "hash-threshold", "nonce-a2", now), now);
    expect(same_sender.decision == "CANDIDATE", "same sender with new nonce stays candidate");
    auto after_same_sender = engine.candidate_state("hash-threshold");
    expect(after_same_sender.support_count == 1, "same sender must not increase support_count");

    auto confirmed = engine.evaluate(message("sender-b", "hash-threshold", "nonce-b", now), now);
    expect(confirmed.decision == "CONFIRMED", "distinct trusted senders should confirm at threshold");
    auto snapshot = engine.candidate_state("hash-threshold");
    expect(snapshot.support_count == 2, "support_count must equal distinct trusted supporters");
    expect(snapshot.status == "CONFIRMED", "candidate status must be confirmed");
}

void test_save_reload_and_ttl() {
    const std::time_t now = 3000;
    const auto path = pool_path("reload.json");
    set_env("AEGIS_V2X_CANDIDATE_POOL_PATH", path);
    {
        aegisdrive::V2XPolicyEngine engine;
        engine.clear_candidates();
        auto first = engine.evaluate(message("sender-a", "hash-reload", "nonce-reload-a", now, 3), now);
        expect(first.decision == "CANDIDATE", "reload fixture should create candidate");
    }
    {
        aegisdrive::V2XPolicyEngine reloaded;
        auto snapshot = reloaded.candidate_state("hash-reload");
        expect(snapshot.support_count == 1, "reload must preserve support_count");
        expect(snapshot.supporters.size() == 1, "reload must preserve supporters");
        auto expired = reloaded.evaluate(message("sender-b", "hash-reload", "nonce-reload-b", now + 61, 3), now + 61);
        expect(expired.decision == "EXPIRED", "candidate must expire after TTL reload");
        expect(expired.reason_code == "CANDIDATE_TTL_EXPIRED", "TTL reason mismatch");
    }
}

}

int main() {
    try {
        test_reject_paths();
        test_replay_and_distinct_supporters();
        test_save_reload_and_ttl();
        std::cout << "PASS test_v2x_policy\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_v2x_policy: " << exc.what() << "\n";
        return 1;
    }
}
