#include "aegisdrive_gateway/signal_replay_detector.hpp"

namespace aegisdrive {

std::vector<std::string> SignalReplayDetector::inspect(const std::string& path, long long timestamp_seconds) {
    std::vector<std::string> findings;
    const auto it = last_timestamp_.find(path);
    if (timestamp_seconds < 1700000000) {
        findings.push_back("stale_signal_replay");
    }
    if (it != last_timestamp_.end() && timestamp_seconds < it->second) {
        findings.push_back("replay_suspected");
    }
    last_timestamp_[path] = timestamp_seconds;
    return findings;
}

}
