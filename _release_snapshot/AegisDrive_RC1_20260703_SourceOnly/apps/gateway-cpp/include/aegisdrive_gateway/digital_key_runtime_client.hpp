#pragma once

#include "../third_party/json.hpp"

namespace aegisdrive {

class DigitalKeyRuntimeClient {
public:
    nlohmann::json readonly_summary() const;
};

}
