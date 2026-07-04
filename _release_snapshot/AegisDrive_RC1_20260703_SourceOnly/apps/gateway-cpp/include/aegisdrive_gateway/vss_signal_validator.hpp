#pragma once

#include <string>
#include <unordered_map>
#include <vector>

namespace aegisdrive {

struct SignalValue {
    std::string type;
    std::string raw_value;
};

class VssSignalValidator {
public:
    VssSignalValidator();
    std::vector<std::string> validate(const std::string& path, const SignalValue& value) const;

private:
    std::unordered_map<std::string, std::string> catalog_;
};

}
