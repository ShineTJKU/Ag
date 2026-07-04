#include "aegisdrive_gateway/time_utils.hpp"

#include <chrono>
#include <iostream>
#include <regex>
#include <stdexcept>
#include <thread>

namespace {

void expect(bool condition, const std::string& message) {
    if (!condition) {
        throw std::runtime_error(message);
    }
}

void test_utc_now_iso() {
    const auto first = aegisdrive::utc_now_iso();
    std::this_thread::sleep_for(std::chrono::milliseconds(1100));
    const auto second = aegisdrive::utc_now_iso();

    const std::regex iso_pattern(R"(^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$)");
    expect(std::regex_match(first, iso_pattern), "first timestamp must be UTC ISO-8601");
    expect(std::regex_match(second, iso_pattern), "second timestamp must be UTC ISO-8601");
    expect(first != "2026-06-14T00:00:00Z", "timestamp must not use the fixed audit fixture");
    expect(first != second, "consecutive timestamps must not stay fixed");
}

void test_epoch_progresses() {
    const auto first = aegisdrive::utc_now_epoch_seconds();
    std::this_thread::sleep_for(std::chrono::milliseconds(1100));
    const auto second = aegisdrive::utc_now_epoch_seconds();
    expect(second >= first + 1, "epoch helper must advance with wall clock time");
}

}  // namespace

int main() {
    try {
        test_utc_now_iso();
        test_epoch_progresses();
        std::cout << "PASS test_time_utils\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_time_utils: " << exc.what() << "\n";
        return 1;
    }
}
