#pragma once

#include <optional>
#include <string>
#include <vector>

#include "../third_party/json.hpp"

namespace aegisdrive {

struct ValidationError {
    std::string reason_code;
    std::string failure_reason;
};

class SafeJson {
public:
    static std::optional<nlohmann::json> parse(const std::string& body, ValidationError& error);
    static bool require_object_field(const nlohmann::json& payload, const std::string& field, ValidationError& error);
    static bool require_string_field(const nlohmann::json& payload, const std::string& field, ValidationError& error);
    static bool require_array_field(const nlohmann::json& payload, const std::string& field, ValidationError& error);
};

}
