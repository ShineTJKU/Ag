#include "aegisdrive_gateway/consumption_store.hpp"

#include <cstdio>
#include <cstdint>
#include <filesystem>
#include <fstream>
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

#if defined(_WIN32)
#include <windows.h>
#endif

// test_consumption_store.cpp - RM2-08D: durable, crash-safe, dependency-free
// local store for the offline Digital Key ConsumptionLedger.
//
// These tests drive a REAL file on disk (the analog of the Go real-DB
// integration tests) through the production save()/load() code paths:
//   * fresh store (missing file) -> empty ledger
//   * save -> load round-trip (counter + markers preserved)
//   * process-restart survival: a NEW store instance pointing at the same file
//     loads the SAME anti-replay state (replay / rollback still rejected)
//   * atomic overwrite: a later, larger snapshot replaces an earlier one cleanly
//   * fail-closed integrity: tampered payload / truncation / version drift all
//     make load() return ok=false (never silently reset, which would permit
//     replays)
//   * consume_persist: ALLOW -> durably persisted + marker present after
//     restart; a replay of the SAME slot is rejected; a store that cannot be
//     written is reported via persisted=false (fail-closed, not granted).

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

// Fixed device key + frozen request fixture (identical to test_offline_dk_decision).
const std::string kDevPubX = "60fed4ba255a9d31c961eb74c6356d68c049b8923b61fa6ce669622e60f29fb6";
const std::string kDevPubY = "7903fe1008b8bc99a41ae9e95628bc64f2f1b20c2d7e9f5177a3c294d4462299";
const std::string kCp = "0xabababababababababababababababababababababababababababababababab";
const std::string kPd = "0xcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd";
const std::string kSigBase = "3045022100bb1ac462274bb52150131a8744bd9782bd9e94bca2587206531b5954ee41fd9202203e16cc2041a838709a0adaaf4c8a11818ba541344886ac04011747b024674ba0";
const std::int64_t kNow = 1786363200;

aegisdrive::offline::DevicePublicKey resolve_device(const std::string&) {
    aegisdrive::offline::DevicePublicKey k;
    k.x = unhex(kDevPubX);
    k.y = unhex(kDevPubY);
    k.present = true;
    return k;
}

aegisdrive::offline::OfflineLease make_lease() {
    aegisdrive::offline::OfflineLease l;
    l.lease_id = "L-08B-1";
    l.device_id = "DEV-1";
    l.vehicle_id = "VEH-1";
    l.gateway_id = "GW-1";
    l.authority_checkpoint_id = kCp;
    l.binding_digest = "0x303f787f54d2a0c94b9e5d6180db797e56a9623fb91c172e0a7078b70d77d1e5";
    l.allowed_actions = {"UNLOCK", "LOCK"};
    l.validity_start_unix = kNow - 3600;
    l.validity_end_unix = kNow + 3600;
    l.remaining_use_count = 3;
    l.max_use_count = 3;
    l.capability_epoch_at_issue = 42;
    l.trust_epoch_at_issue = 7;
    l.status = "ACTIVE";
    return l;
}

aegisdrive::offline::OfflineUseRequest make_req(std::uint32_t seq, std::uint64_t counter,
                                                const std::string& sig) {
    aegisdrive::offline::OfflineUseRequest r;
    r.protocol_version = "v1";
    r.request_id = "REQ-" + std::to_string(seq);
    r.lease_id = "L-08B-1";
    r.sequence_no = seq;
    r.counter = counter;
    r.device_id = "DEV-1";
    r.vehicle_id = "VEH-1";
    r.gateway_id = "GW-1";
    r.action = "UNLOCK";
    r.nonce = "a-nonce";
    r.authority_checkpoint_id = kCp;
    r.payload_digest = kPd;
    r.requested_at_unix = kNow;
    r.signature = unhex(sig);
    return r;
}

// Portable process id (avoids <unistd.h>/<process.h> conditional noise).
int GetCurrentProcessIdSafe() {
#if defined(_WIN32)
    return static_cast<int>(::GetCurrentProcessId());
#else
    return static_cast<int>(::getpid());
#endif
}

// Unique per-run temp directory under the OS temp dir.
std::string make_tmpdir(const std::string& tag) {
    namespace fs = std::filesystem;
    const auto base = fs::temp_directory_path() /
        ("aegisdrive_rm2_08d_" + tag + "_" + std::to_string(GetCurrentProcessIdSafe()));
    std::error_code ec;
    fs::create_directories(base, ec);
    return base.string();
}

bool file_exists(const std::string& path) {
    std::ifstream in(path, std::ios::binary);
    return in.good();
}

}  // namespace

int main() {
    try {
        const std::string dir = make_tmpdir("main");
        const std::string store_path = dir + "/consumption.dat";
        const std::string bogus_dir = dir + "/no_such_dir";

        // --- 1. Fresh store: file missing -> empty ledger (ok=true) ---
        {
            aegisdrive::offline::ConsumptionStore store(store_path);
            auto lr = store.load();
            expect(lr.ok, "fresh load ok");
            expect(lr.ledger.consumed_sequences.empty(), "fresh empty markers");
            expect(lr.ledger.highest_consumed_counter == 0, "fresh zero counter");
        }

        // --- 2. save -> load round-trip preserves counter + markers ---
        {
            aegisdrive::offline::ConsumptionLedger l;
            l.highest_consumed_counter = 7;
            l.consumed_sequences.emplace_back("L-08B-1", 1);
            l.consumed_sequences.emplace_back("L-08B-1", 2);
            l.consumed_sequences.emplace_back("L-08B-2", 1);
            aegisdrive::offline::ConsumptionStore store(store_path);
            expect(store.save(l), "save ok");
            expect(file_exists(store_path), "store file created");
            auto lr = store.load();
            expect(lr.ok, "round-trip load ok");
            expect(lr.ledger.highest_consumed_counter == 7, "round-trip counter");
            expect(lr.ledger.consumed_sequences.size() == 3, "round-trip markers count");
            bool has11 = false, has12 = false, has21 = false;
            for (const auto& m : lr.ledger.consumed_sequences) {
                if (m.first == "L-08B-1" && m.second == 1) has11 = true;
                if (m.first == "L-08B-1" && m.second == 2) has12 = true;
                if (m.first == "L-08B-2" && m.second == 1) has21 = true;
            }
            expect(has11 && has12 && has21, "round-trip all markers present");
        }

        // --- 3. process-restart survival: NEW store instance reads same state ---
        {
            aegisdrive::offline::ConsumptionStore restart(store_path);  // fresh instance
            auto lr = restart.load();
            expect(lr.ok, "restart load ok");
            expect(lr.ledger.highest_consumed_counter == 7, "restart counter survives");
            expect(lr.ledger.consumed_sequences.size() == 3, "restart markers survive");
        }

        // --- 4. atomic overwrite: a later larger snapshot replaces cleanly ---
        {
            aegisdrive::offline::ConsumptionLedger l2;
            l2.highest_consumed_counter = 9;
            l2.consumed_sequences.emplace_back("L-08B-1", 1);
            l2.consumed_sequences.emplace_back("L-08B-1", 2);
            l2.consumed_sequences.emplace_back("L-08B-2", 1);
            l2.consumed_sequences.emplace_back("L-08B-1", 3);  // added later
            aegisdrive::offline::ConsumptionStore store(store_path);
            expect(store.save(l2), "overwrite save ok");
            auto lr = store.load();
            expect(lr.ok, "overwrite load ok");
            expect(lr.ledger.highest_consumed_counter == 9, "overwrite counter");
            expect(lr.ledger.consumed_sequences.size() == 4, "overwrite markers count");
        }

        // --- 5. tamper detection: flip a byte in the payload region -> fail-closed ---
        {
            std::string raw;
            {
                std::ifstream in(store_path, std::ios::binary);
                std::ostringstream ss; ss << in.rdbuf(); raw = ss.str();
            }
            // Flip a byte inside the stored payload (not the footer digest).
            const std::size_t body_start = raw.find("AGISDK-CONSUMPTION-STORE");
            expect(body_start != std::string::npos, "tamper: payload tag found");
            const std::size_t footer = raw.rfind("sha256=");
            expect(footer != std::string::npos && footer > body_start, "tamper: footer found");
            const std::size_t flip_at = body_start + 7;  // inside magic "CONSUMPTION" area
            if (raw[flip_at] == 'X') raw[flip_at] = 'Y'; else raw[flip_at] = 'X';
            {
                std::ofstream out(store_path, std::ios::binary | std::ios::trunc);
                out.write(raw.data(), static_cast<std::streamsize>(raw.size()));
            }
            aegisdrive::offline::ConsumptionStore store(store_path);
            auto lr = store.load();
            expect(!lr.ok, "tampered store rejected (fail-closed)");
            expect(!lr.error.empty(), "tampered store: error populated");
        }

        // restore a valid store for the remaining integrity tests
        {
            aegisdrive::offline::ConsumptionLedger l;
            l.highest_consumed_counter = 4;
            l.consumed_sequences.emplace_back("L-08B-1", 1);
            aegisdrive::offline::ConsumptionStore store(store_path);
            expect(store.save(l), "restore save ok");
        }

        // --- 6. truncation -> fail-closed ---
        {
            {
                std::string raw;
                { std::ifstream in(store_path, std::ios::binary); std::ostringstream ss; ss << in.rdbuf(); raw = ss.str(); }
                raw = raw.substr(0, raw.size() - 6);  // chop part of the footer
                std::ofstream out(store_path, std::ios::binary | std::ios::trunc);
                out.write(raw.data(), static_cast<std::streamsize>(raw.size()));
            }
            aegisdrive::offline::ConsumptionStore store(store_path);
            auto lr = store.load();
            expect(!lr.ok, "truncated store rejected (fail-closed)");
        }

        // restore again
        {
            aegisdrive::offline::ConsumptionLedger l;
            l.highest_consumed_counter = 4;
            l.consumed_sequences.emplace_back("L-08B-1", 1);
            aegisdrive::offline::ConsumptionStore store(store_path);
            expect(store.save(l), "restore-2 save ok");
        }

        // --- 7. version drift -> fail-closed ---
        {
            {
                std::string raw;
                { std::ifstream in(store_path, std::ios::binary); std::ostringstream ss; ss << in.rdbuf(); raw = ss.str(); }
                // "version=1" -> "version=9", then recompute would be wrong; but the
                // digest is computed over the payload so a hand edit makes digests
                // mismatch FIRST in this format. The version guard still matters for
                // future on-disk versions where the digest is preserved. We assert a
                // fail (via digest-or-version) is safe: load must not succeed.
                const std::size_t v = raw.find("version=");
                expect(v != std::string::npos, "version drift: version= found");
                raw.replace(v + 8, 1, "9");
                std::ofstream out(store_path, std::ios::binary | std::ios::trunc);
                out.write(raw.data(), static_cast<std::streamsize>(raw.size()));
            }
            aegisdrive::offline::ConsumptionStore store(store_path);
            auto lr = store.load();
            expect(!lr.ok, "version-drifted store rejected (fail-closed)");
        }

        // --- 8. consume_persist: ALLOW -> persisted; replay rejected after restart ---
        {
            const std::string p = dir + "/consume.dat";
            aegisdrive::offline::ConsumptionStore store(p);
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto lease = make_lease();

            auto out = aegisdrive::offline::consume_persist(
                store, ver, lease, make_req(1, 1, kSigBase), kNow);
            expect(out.verdict.allow, "consume_persist ALLOW on first use");
            expect(out.persisted, "consume_persist persisted=true");
            expect(out.verdict.reason_code == aegisdrive::offline::kReasonOk, "consume_persist reason ALLOW");

            // "restart": fresh store -> fresh verifier, same durable file.
            aegisdrive::offline::ConsumptionStore restart(p);
            auto lr = restart.load();
            expect(lr.ok, "consume restart load ok");
            expect(lr.ledger.highest_consumed_counter == 1, "consume restart highest counter");
            bool mark = false;
            for (const auto& m : lr.ledger.consumed_sequences)
                if (m.first == "L-08B-1" && m.second == 1) mark = true;
            expect(mark, "consume restart marker present");

            // Replay of the SAME slot (seq=1, counter=1) must be DENIED after restart.
            aegisdrive::offline::OfflineDkVerifier ver2(&resolve_device);
            auto replay = aegisdrive::offline::consume_persist(
                restart, ver2, lease, make_req(1, 1, kSigBase), kNow);
            expect(!replay.verdict.allow, "replay after restart denied");
            expect(!replay.persisted, "replay not persisted");
        }

        // --- 9. consume_persist: store that cannot be written -> persisted=false (fail-closed) ---
        {
            const std::string p = bogus_dir + "/consume.dat";  // dir does not exist
            aegisdrive::offline::ConsumptionStore store(p);
            aegisdrive::offline::OfflineDkVerifier ver(&resolve_device);
            auto lease = make_lease();

            // load() => fresh empty (file missing), pure decision would ALLOW.
            auto out = aegisdrive::offline::consume_persist(
                store, ver, lease, make_req(1, 1, kSigBase), kNow);
            expect(!out.verdict.allow, "write-fail: not granted (fail-closed)");
            expect(!out.persisted, "write-fail: persisted=false");
        }

        std::cout << "PASS test_consumption_store\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_consumption_store: " << exc.what() << "\n";
        return 1;
    }
}