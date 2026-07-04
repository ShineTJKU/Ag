#include "aegisdrive_gateway/cross_domain_consistency_checker.hpp"

namespace aegisdrive {

std::vector<std::string> CrossDomainConsistencyChecker::evaluate(const GatewayContext& context) const {
    std::vector<std::string> findings;
    if (context.ota_status == "installed" && context.ota_active_slot == "A") {
        findings.push_back("ota_state_inconsistent");
    }
    if (context.vehicle_speed >= 120.0 && context.digital_key_unlock) {
        findings.push_back("unsafe_unlock_context");
    }
    if (context.road_hazard == "high" && context.vehicle_speed >= 100.0) {
        findings.push_back("v2x_signal_conflict");
    }
    if (context.ota_install_result == "success" && !context.manifest_package_hash.empty() &&
        context.manifest_package_hash != context.attested_package_hash) {
        findings.push_back("ota_attestation_mismatch");
    }
    if (context.ota_status == "installed" && !context.update_agent_recorded_install) {
        findings.push_back("forged_signal_suspected");
    }
    return findings;
}

}
