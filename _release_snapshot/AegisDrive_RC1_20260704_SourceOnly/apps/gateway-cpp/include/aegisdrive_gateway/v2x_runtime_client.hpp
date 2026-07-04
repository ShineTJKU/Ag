#pragma once

#include "../third_party/json.hpp"

namespace aegisdrive {

class V2XRuntimeClient {
public:
    nlohmann::json readonly_summary() const;
};

}
