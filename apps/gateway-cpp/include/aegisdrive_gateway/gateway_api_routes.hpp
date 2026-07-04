#pragma once

#include <mutex>
#include <set>
#include <string>
#include <vector>

#include "../third_party/httplib.h"
#include "../third_party/json.hpp"
#include "campaign_policy_guard.hpp"
#include "cloud_profile_client.hpp"
#include "cross_domain_consistency_checker.hpp"
#include "decision_result.hpp"
#include "digital_key_runtime_client.hpp"
#include "digital_key_policy.hpp"
#include "evidence_event_factory.hpp"
#include "gateway_context.hpp"
#include "gateway_identity_manager.hpp"
#include "gateway_ota_runtime.hpp"
#include "ota_runtime_client.hpp"
#include "ota_install_policy_guard.hpp"
#include "signal_policy_engine.hpp"
#include "v2x_runtime_client.hpp"
#include "v2x_policy.hpp"

namespace aegisdrive {

struct RiskRecord {
    std::string risk_id;
    std::string risk_type;
    std::string risk_level;
    std::string domain;
    std::string vehicle_id;
    std::string gateway_id;
    std::string source;
    std::string reason_code;
    std::string payload_hash;
    std::string timestamp;
    std::string policy_id;
    std::string evidence_id;
    std::string anchor_status;
};

class GatewayApiRoutes {
public:
    void initialize_identity();
    void register_routes(httplib::Server& server);

private:
    DecisionResult evaluate_verify_install(const nlohmann::json& payload) const;
    DecisionResult evaluate_signals(const nlohmann::json& payload);
    DecisionResult evaluate_context(const nlohmann::json& payload);
    DecisionResult create_evidence(const nlohmann::json& payload);
    nlohmann::json gateway_profile_response() const;
    nlohmann::json gateway_digital_key_evaluate(const nlohmann::json& payload);
    nlohmann::json gateway_ota_install(const nlohmann::json& payload);
    nlohmann::json gateway_v2x_evaluate(const nlohmann::json& payload);
    nlohmann::json latest_context_response() const;
    nlohmann::json risks_response(std::size_t limit) const;
    void record_risk(const DecisionResult& result, const std::string& vehicle_id, const std::string& gateway_id, const std::string& domain, const std::string& source);

    mutable std::mutex mutex_;
    GatewayOtaRuntime ota_runtime_;
    GatewayIdentityManager identity_manager_;
    GatewayContext latest_context_;
    bool has_context_ = false;
    std::vector<RiskRecord> risks_;
    std::vector<std::string> payload_hashes_;
    std::string prev_event_hash_;
    SignalPolicyEngine signal_engine_;
    DigitalKeyPolicyEngine digital_key_engine_;
    V2XPolicyEngine v2x_engine_;
    CloudProfileClient cloud_profile_client_;
    OtaRuntimeClient ota_runtime_client_;
    DigitalKeyRuntimeClient digital_key_runtime_client_;
    V2XRuntimeClient v2x_runtime_client_;
    std::set<std::string> runtime_seen_v2x_nonces_;
};

}
