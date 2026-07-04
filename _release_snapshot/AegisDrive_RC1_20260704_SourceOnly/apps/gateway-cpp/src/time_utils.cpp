#include "aegisdrive_gateway/time_utils.hpp"

#include <chrono>
#include <ctime>

namespace aegisdrive {

std::string utc_now_iso() {
    using clock = std::chrono::system_clock;
    const auto now = clock::now();
    const auto time = clock::to_time_t(now);
    std::tm tm{};
#if defined(_WIN32)
    gmtime_s(&tm, &time);
#else
    gmtime_r(&time, &tm);
#endif
    char buffer[32];
    std::strftime(buffer, sizeof(buffer), "%Y-%m-%dT%H:%M:%SZ", &tm);
    return buffer;
}

long long utc_now_epoch_seconds() {
    using clock = std::chrono::system_clock;
    return static_cast<long long>(clock::to_time_t(clock::now()));
}

}  // namespace aegisdrive
