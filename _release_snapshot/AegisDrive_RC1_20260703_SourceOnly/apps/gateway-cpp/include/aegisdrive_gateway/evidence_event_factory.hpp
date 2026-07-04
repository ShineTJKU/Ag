#pragma once

#include <string>
#include <vector>

#include "decision_result.hpp"
#include "evidence_policy.hpp"

namespace aegisdrive {

struct EvidenceEventInput {
    std::string request_id;
    std::string trace_id;
    std::string vehicle_id;
    std::string gateway_id;
    std::string event_type;
    std::string domain;
    std::string risk_level;
    std::string payload_hash;
    long long seq = 0;
};

class EvidenceEventFactory {
public:
    EvidenceEventRecord create(const EvidenceEventInput& input, const std::string& previous_hash, bool chain_online, const std::vector<std::string>& existing_payload_hashes) const;
};

} // namespace aegisdrive
