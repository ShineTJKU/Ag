#include "aegisdrive_gateway/signal_flood_detector.hpp"

namespace aegisdrive {

std::vector<std::string> SignalFloodDetector::inspect(const std::string& path, long long timestamp_seconds) {
    auto& values = history_[path];
    values.push_back(timestamp_seconds);
    if (values.size() > 5) {
        values.erase(values.begin());
    }
    if (values.size() >= 4 && values.back() - values.front() <= 1) {
        return {"signal_flood"};
    }
    return {};
}

}
