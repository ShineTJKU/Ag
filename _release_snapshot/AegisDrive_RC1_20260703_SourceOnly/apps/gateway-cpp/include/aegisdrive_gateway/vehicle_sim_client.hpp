#pragma once

#include <string>

namespace aegisdrive {

struct VehicleSimResult {
    std::string status;
    std::string error;
};

class VehicleSimClient {
public:
    VehicleSimResult install(const std::string& package_path, const std::string& target_version, const std::string& vehicle_id) const;
    VehicleSimResult lock_unlock(const std::string& vehicle_id, const std::string& action) const;
};

}
