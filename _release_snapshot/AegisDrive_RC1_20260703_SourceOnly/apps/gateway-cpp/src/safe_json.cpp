#include "aegisdrive_gateway/safe_json.hpp"

namespace aegisdrive {

std::optional<nlohmann::json> SafeJson::parse(const std::string& body, ValidationError& error) {
    try {
        return nlohmann::json::parse(body);
    } catch (const std::exception& exc) {
        error.reason_code = "invalid_json_schema";
        error.failure_reason = exc.what();
        return std::nullopt;
    }
}

bool SafeJson::require_object_field(const nlohmann::json& payload, const std::string& field, ValidationError& error) {
    if (!payload.contains(field) || !payload.at(field).is_object()) {
        error.reason_code = "missing_field";
        error.failure_reason = "missing required field: " + field;
        return false;
    }
    return true;
}

bool SafeJson::require_string_field(const nlohmann::json& payload, const std::string& field, ValidationError& error) {
    if (!payload.contains(field) || !payload.at(field).is_string()) {
        error.reason_code = "missing_field";
        error.failure_reason = "missing required field: " + field;
        return false;
    }
    return true;
}

bool SafeJson::require_array_field(const nlohmann::json& payload, const std::string& field, ValidationError& error) {
    if (!payload.contains(field) || !payload.at(field).is_array()) {
        error.reason_code = "missing_field";
        error.failure_reason = "missing required field: " + field;
        return false;
    }
    return true;
}

}
