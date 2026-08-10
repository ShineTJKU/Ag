#include "aegisdrive_gateway/consumption_store.hpp"

#include <algorithm>
#include <cstdio>
#include <cstdint>
#include <fstream>
#include <sstream>
#include <string>
#include <utility>

#define _CRT_SECURE_NO_WARNINGS

#if defined(_WIN32)
#include <io.h>
#include <windows.h>
#else
#include <cstdlib>
#include <filesystem>
#endif

#include "aegisdrive_gateway/hash_utils.hpp"

// consumption_store.cpp - RM2-08D durable, crash-safe, dependency-free file
// store for the offline Digital Key ConsumptionLedger. See consumption_store.hpp
// for the design and fail-closed contract.
//
// On-disk format (version 1):
//   AGISDK-CONSUMPTION-STORE
//   version=1
//   BEGIN
//   counter=<highest_consumed_counter>
//   seq=<lease_id>\t<sequence_no>            (one line per consumed marker)
//   ...
//   END
//   sha256=<64 hex over the exact canonical payload>
//
// The canonical payload (the bytes the integrity footer covers) starts at the
// first line "AGISDK-CONSUMPTION-STORE" and ends at the END line. It is built
// by canonical_payload() which sorts markers lexicographically by (lease, seq)
// so the fingerprint is deterministic regardless of mark order.
//
// Atomic write: we write to a temp file in the same directory, flush the buffer,
// perform an OS-level flush (so data durability on power loss is best-effort but
// the DA TA content is on disk before rename), then atomically rename over the
// destination. A crash before the rename leaves the old full file intact; a
// crash after the rename leaves the new full file intact. No torn file is ever
// visible under the production path.

namespace aegisdrive {
namespace offline {

namespace {

const char kMagic[] = "AGISDK-CONSUMPTION-STORE";

std::string trim(const std::string& s) {
    const char* ws = " \t\r\n";
    const std::size_t b = s.find_first_not_of(ws);
    if (b == std::string::npos) return "";
    const std::size_t e = s.find_last_not_of(ws);
    return s.substr(b, e - b + 1);
}

// Flush a C stdio stream's buffer AND issue an OS-level flush so the content is
// on disk before we rename. On Windows FileFlushBuffers flushes the kernel
// buffer; on POSIX fsync does the same.
bool os_flush(std::FILE* f) {
#if defined(_WIN32)
    const int fd = _fileno(f);
    if (fd < 0) return false;
    const HANDLE h = reinterpret_cast<HANDLE>(_get_osfhandle(fd));
    if (h == INVALID_HANDLE_VALUE) return false;
    return FlushFileBuffers(h) != 0;
#else
    return std::fflush(f) == 0 && ::fsync(fileno(f)) == 0;
#endif
}

// Atomically move `tmp` over `dst`, replacing any existing file.
bool atomic_replace(const std::string& tmp, const std::string& dst) {
#if defined(_WIN32)
    const std::wstring tmpw(tmp.begin(), tmp.end());
    const std::wstring dstw(dst.begin(), dst.end());
    return ::MoveFileExW(tmpw.c_str(), dstw.c_str(),
                         MOVEFILE_REPLACE_EXISTING | MOVEFILE_WRITE_THROUGH) != 0;
#else
    std::error_code ec;
    std::filesystem::rename(tmp, dst, ec);
    return !ec;
#endif
}

bool read_whole_file(const std::string& path, std::string& out) {
    std::ifstream in(path, std::ios::binary);
    if (!in) return false;
    std::ostringstream ss;
    ss << in.rdbuf();
    out = ss.str();
    return in.good() || in.eof();
}

}  // namespace

ConsumptionStore::ConsumptionStore(std::string store_path) : path_(std::move(store_path)) {}

std::string ConsumptionStore::canonical_payload(const ConsumptionLedger& ledger) const {
    // Deterministic ordering for the marker list (independent of insertion order).
    std::vector<std::pair<std::string, std::uint32_t>> markers = ledger.consumed_sequences;
    std::sort(markers.begin(), markers.end());

    std::string payload;
    payload += kMagic;
    payload += "\nversion=" + std::to_string(kConsumptionStoreVersion);
    payload += "\nBEGIN\n";
    payload += "counter=" + std::to_string(ledger.highest_consumed_counter) + "\n";
    for (const auto& m : markers) {
        payload += "seq=" + m.first + "\t" + std::to_string(m.second) + "\n";
    }
    payload += "END\n";
    return payload;
}

LoadResult ConsumptionStore::load() const {
    LoadResult result;

    // Fresh gateway: no store file yet -> empty ledger (not an error).
    // (Distinguish "file missing" from a genuine read error on an existing file
    // by attempting the read; an empty store still has the magic+footer.)
    std::string raw;
    std::ifstream probe(path_, std::ios::binary);
    if (!probe) {
        result.ok = true;
        return result;  // ledger defaults to empty
    }
    probe.close();

    if (!read_whole_file(path_, raw)) {
        result.error = "io error reading store";
        return result;
    }

    // Split off the trailing sha256=<!-- line.
    const std::string footer_prefix = "\nsha256=";
    const std::size_t fp = raw.rfind(footer_prefix);
    if (fp == std::string::npos) {
        result.error = "store missing integrity footer";
        return result;
    }
    // Include the trailing newline (fp is the index of the '\'n' before 'sha256=') so
    // payload_bytes EXACTLY matches canonical_payload(), which ends with 'END\n'.
    const std::string payload_bytes = raw.substr(0, fp + 1);
    const std::string stored_digest = trim(raw.substr(fp + footer_prefix.size()));
    if (stored_digest.size() != 64) {
        result.error = "store integrity footer malformed";
        return result;
    }

    const std::string actual = sha256_hex(payload_bytes);
    if (actual != stored_digest) {
        result.error = "store integrity mismatch (tampered or truncated)";
        return result;
    }

    // Verify magic + version (fail-closed on drift).
    const std::string magic_line = std::string(kMagic) + "\n";
    if (payload_bytes.compare(0, magic_line.size(), magic_line) != 0) {
        result.error = "store magic missing";
        return result;
    }
    std::istringstream body(payload_bytes.substr(magic_line.size()));
    std::string line;
    bool in_body = false;
    bool seen_begin = false;
    bool seen_end = false;
    std::uint64_t counter = 0;
    ConsumptionLedger ledger;
    while (std::getline(body, line)) {
        const std::string t = trim(line);
        if (t.empty()) continue;
        if (t.rfind("version=", 0) == 0) {
            int v = -1;
            try { v = std::stoi(t.substr(8)); } catch (...) {}
            if (v != kConsumptionStoreVersion) {
                result.error = "store version drift (got " + std::to_string(v) + ")";
                return result;
            }
            continue;
        }
        if (t == "BEGIN") { seen_begin = true; in_body = true; continue; }
        if (t == "END") { seen_end = true; in_body = false; continue; }
        if (!in_body || seen_end) continue;
        if (t.rfind("counter=", 0) == 0) {
            try { counter = std::stoull(t.substr(8)); }
            catch (...) { result.error = "store counter malformed"; return result; }
            continue;
        }
        if (t.rfind("seq=", 0) == 0) {
            const std::string rest = t.substr(4);
            const std::size_t tab = rest.find('\t');
            if (tab == std::string::npos) {
                result.error = "store seq line malformed (no tab)";
                return result;
            }
            std::string lease = rest.substr(0, tab);
            std::string seqstr = trim(rest.substr(tab + 1));
            std::uint32_t seq = 0;
            try { seq = static_cast<std::uint32_t>(std::stoul(seqstr)); }
            catch (...) { result.error = "store seq number malformed"; return result; }
            // no duplicate markers allowed on load (would indicate corruption)
            for (const auto& m : ledger.consumed_sequences) {
                if (m.first == lease && m.second == seq) {
                    result.error = "store duplicate seq marker";
                    return result;
                }
            }
            ledger.consumed_sequences.emplace_back(std::move(lease), seq);
            continue;
        }
        // unknown line inside body -> reject (strict, fail-closed)
        result.error = "store unknown body line";
        return result;
    }
    if (!seen_begin || !seen_end) {
        result.error = "store BEGIN/END block missing";
        return result;
    }
    ledger.highest_consumed_counter = counter;

    result.ok = true;
    result.ledger = std::move(ledger);
    return result;
}

bool ConsumptionStore::save(const ConsumptionLedger& ledger) {
    const std::string payload = canonical_payload(ledger);
    const std::string digest = sha256_hex(payload);
    const std::string final = payload + "sha256=" + digest + "\n";

    // Temp file placed in the SAME directory as the target so the atomic rename
    // stays within one filesystem (guaranteed atomic on POSIX; MoveFileExW
    // REPLACE_EXISTING on Windows).
    const std::size_t slash = path_.find_last_of("/\\");
    const std::string dir = (slash == std::string::npos) ? "." : path_.substr(0, slash);
    const std::string tmp = dir + "/.consumption_store.tmp";

    std::FILE* f = std::fopen(tmp.c_str(), "wb");
    if (!f) return false;
    bool ok = true;
    if (final.size() != std::fwrite(final.data(), 1, final.size(), f)) ok = false;
    if (!os_flush(f)) ok = false;
    if (std::fclose(f) != 0) ok = false;
    if (!ok) {
        std::remove(tmp.c_str());
        return false;
    }
    if (!atomic_replace(tmp, path_)) {
        std::remove(tmp.c_str());
        return false;
    }
    return true;
}

ConsumeOutcome consume_persist(ConsumptionStore& store,
                               const OfflineDkVerifier& verifier,
                               const OfflineLease& lease,
                               const OfflineUseRequest& req,
                               std::int64_t now_unix) {
    ConsumeOutcome outcome;

    // 1. Reference state: load the CURRENT durable ledger. If the store is
    //    corrupt we FAIL CLOSED - we must not decide against a ledger we cannot
    //    trust (that would permit replays).
    LoadResult lr = store.load();
    if (!lr.ok) {
        Verdict fail;
        fail.allow = false;
        fail.reason_code = std::string();       // application-level gate, not a protocol reason
        fail.lease_id = lease.lease_id;
        fail.verified_at_unix = now_unix;
        outcome.verdict = fail;
        outcome.persisted = false;
        return outcome;
    }
    ConsumptionLedger ledger = lr.ledger;

    // 2. Pure frozen 8-step decision against the durable ledger.
    Verdict v = verifier.verify_offline_use(lease, req, ledger, now_unix);
    outcome.verdict = v;
    if (!v.allow) return outcome;  // frozen reason preserved; nothing persisted

    // 3. ALLOW: mark the slot consumed, atomically persist. If the durable write
    //    fails we do NOT grant the use (fail-closed) - verdict.allow forced false.
    mark_consumed(ledger, lease.lease_id, req.sequence_no, req.counter);
    if (!store.save(ledger)) {
        outcome.verdict.allow = false;
        outcome.verdict.reason_code.clear();    // persisted=false is the signal
        outcome.persisted = false;
        return outcome;
    }
    outcome.persisted = true;
    outcome.persisted_ledger = ledger;
    return outcome;
}

}  // namespace offline
}  // namespace aegisdrive