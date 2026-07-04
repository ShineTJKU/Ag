#include "aegisdrive_gateway/vss_signal_validator.hpp"

namespace aegisdrive {

VssSignalValidator::VssSignalValidator() : catalog_{
    {"Vehicle.Speed", "number"},
    {"Vehicle.Body.Doors.FrontLeft.IsOpen", "boolean"},
    {"Vehicle.Body.Doors.FrontRight.IsOpen", "boolean"},
    {"Vehicle.Powertrain.Transmission.CurrentGear", "string"},
    {"Vehicle.ADAS.Warning.RoadHazard", "string"},
    {"Vehicle.AegisDrive.OTA.Status", "string"},
    {"Vehicle.AegisDrive.OTA.TargetVersion", "string"},
    {"Vehicle.AegisDrive.OTA.ActiveSlot", "string"},
    {"Vehicle.AegisDrive.OTA.InstallResult", "string"},
    {"Vehicle.AegisDrive.Security.RiskLevel", "string"},
    {"Vehicle.AegisDrive.Security.AttackCount", "number"},
    {"Vehicle.AegisDrive.Evidence.PendingCount", "number"},
    {"Vehicle.AegisDrive.Evidence.AnchorStatus", "string"},
} {}

std::vector<std::string> VssSignalValidator::validate(const std::string& path, const SignalValue& value) const {
    std::vector<std::string> errors;
    const bool is_private_extension = path.rfind("Vehicle.AegisDrive.", 0) == 0;
    const auto it = catalog_.find(path);
    if (it == catalog_.end() && !is_private_extension) {
        errors.push_back("invalid_signal_path");
        return errors;
    }
    const std::string expected = it == catalog_.end() ? "string" : it->second;
    if (expected != value.type) {
        errors.push_back("invalid_signal_type");
    }
    return errors;
}

}
