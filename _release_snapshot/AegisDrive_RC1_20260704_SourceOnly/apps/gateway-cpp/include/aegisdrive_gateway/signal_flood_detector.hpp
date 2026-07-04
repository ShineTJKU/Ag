#pragma once

#include <string>
#include <unordered_map>
#include <vector>

namespace aegisdrive {

class SignalFloodDetector {
public:
    std::vector<std::string> inspect(const std::string& path, long long timestamp_seconds);

private:
    std::unordered_map<std::string, std::vector<long long>> history_;
};

}
