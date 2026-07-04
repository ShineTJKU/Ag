#pragma once

#include <vector>

#include "gateway_context.hpp"

namespace aegisdrive {

class CrossDomainConsistencyChecker {
public:
    std::vector<std::string> evaluate(const GatewayContext& context) const;
};

}
