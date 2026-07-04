#include "aegisdrive_gateway/gateway_api_routes.hpp"

#include <algorithm>
#include <cstdlib>
#include <ctime>
#include <iomanip>
#include <sstream>

#include "aegisdrive_gateway/ecu_slot_attestation_verifier.hpp"
#include "aegisdrive_gateway/gateway_response_mapper.hpp"
#include "aegisdrive_gateway/hash_utils.hpp"
#include "aegisdrive_gateway/safe_json.hpp"
#include "aegisdrive_gateway/time_utils.hpp"
#include "aegisdrive_gateway/vehicle_sim_client.hpp"

namespace aegisdrive {

namespace {

long long parse_timestamp_seconds(const std::string& timestamp) {
    if (!timestamp.empty() && std::all_of(timestamp.begin(), timestamp.end(), [](unsigned char ch) { return std::isdigit(ch) != 0; })) {
        try {
            return std::stoll(timestamp);
        } catch (...) {
            return 0;
        }
    }
    if (timestamp.size() < 19) {
        return 0;
    }
    std::tm tm = {};
    std::istringstream ss(timestamp.substr(0, 19));
    ss >> std::get_time(&tm, "%Y-%m-%dT%H:%M:%S");
#if defined(_WIN32)
    return _mkgmtime(&tm);
#else
    return timegm(&tm);
#endif
}

long long json_timestamp_seconds(const nlohmann::json& payload) {
    if (!payload.contains("timestamp")) return 0;
    if (payload["timestamp"].is_number_integer()) return payload["timestamp"].get<long long>();
    if (payload["timestamp"].is_number()) return static_cast<long long>(payload["timestamp"].get<double>());
    if (payload["timestamp"].is_string()) return parse_timestamp_seconds(payload["timestamp"].get<std::string>());
    return 0;
}

nlohmann::json evidence_event(const std::string& event_type, const nlohmann::json& profile, const std::string& decision, const std::string& reason_code) {
    return {
        {"event_type", event_type},
        {"domain", event_type.find("OTA") != std::string::npos ? "OTA" : event_type.find("V2X") != std::string::npos ? "V2X" : "DIGITAL_KEY"},
        {"vehicle_id", profile.value("vehicle_id", "")},
        {"gateway_id", profile.value("gateway_id", "")},
        {"decision", decision},
        {"reason_code", reason_code},
        {"source", "GATEWAY_REPORTED"},
        {"created_at", utc_now_iso()},
    };
}

std::string upload_gateway_evidence(const std::string& cloud_base_url, const nlohmann::json& evidence) {
    std::string resolved_url = cloud_base_url;
    if (resolved_url.empty()) {
        const char* env_url = std::getenv("AEGIS_CLOUD_BASE_URL");
        if (env_url && *env_url) {
            resolved_url = env_url;
        }
    }
    if (resolved_url.empty()) return "FAILED";
    httplib::Client client(resolved_url);
    client.set_connection_timeout(2, 0);
    client.set_read_timeout(2, 0);
    auto response = client.Post("/api/v1/evidence/events", evidence.dump(), "application/json");
    if (!response || response->status < 200 || response->status >= 300) {
        return "FAILED";
    }
    return "UPLOADED";
}

}

void GatewayApiRoutes::initialize_identity() {
    identity_manager_.initialize();
}

void GatewayApiRoutes::register_routes(httplib::Server& server) {
    server.Get("/gateway/health", [this](const httplib::Request&, httplib::Response& res) {
        const bool binding_ok = identity_manager_.binding_active();
        const auto& profile = identity_manager_.profile();
        nlohmann::json body = {
            {"success", true},
            {"service", "aegisdrive-gateway-cpp"},
            {"status", binding_ok ? "healthy" : "degraded"},
            {"source", "GATEWAY_REPORTED"},
            {"binding_status", profile.binding_status},
            {"cloud_verified_binding_status", profile.cloud_verified_binding_status},
            {"profile_sync_status", profile.profile_sync_status},
            {"binding_active", binding_ok},
        };
        res.set_content(body.dump(), "application/json");
    });

    server.Get("/gateway/profile", [this](const httplib::Request&, httplib::Response& res) {
        res.set_content(gateway_profile_response().dump(), "application/json");
    });

    server.Post("/gateway/digital-key/evaluate", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(nlohmann::json({{"success", false}, {"decision", "DENY"}, {"reason_code", error.reason_code}, {"source", "GATEWAY_REPORTED"}}).dump(), "application/json");
            return;
        }
        auto body = gateway_digital_key_evaluate(*payload);
        res.status = body.value("http_status", 200);
        res.set_content(body.dump(), "application/json");
    });

    server.Post("/gateway/ota/install", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(nlohmann::json({{"success", false}, {"decision", "DENY"}, {"reason_code", error.reason_code}, {"source", "GATEWAY_REPORTED"}}).dump(), "application/json");
            return;
        }
        try {
            auto body = gateway_ota_install(*payload);
            res.status = body.value("http_status", 200);
            res.set_content(body.dump(), "application/json");
        } catch (const std::exception& exc) {
            res.status = 500;
            res.set_content(nlohmann::json({{"success", false}, {"decision", "DENY"}, {"reason_code", "internal_error"}, {"failure_reason", exc.what()}}).dump(), "application/json");
        } catch (...) {
            res.status = 500;
            res.set_content(nlohmann::json({{"success", false}, {"decision", "DENY"}, {"reason_code", "internal_error"}, {"failure_reason", "unknown exception"}}).dump(), "application/json");
        }
    });

    server.Get("/gateway/ota/progress", [this](const httplib::Request&, httplib::Response& res) {
        const auto profile = identity_manager_.current_profile();
        const std::string vehicle_id = profile.vehicle_id.empty()
            ? cloud_profile_client_.load_profile().value("vehicle_id", "")
            : profile.vehicle_id;
        auto body = ota_runtime_.get_progress(vehicle_id);
        nlohmann::json wrapper = {
            {"success", true},
            {"service", "aegisdrive-gateway-cpp"},
            {"source", "GATEWAY_REPORTED"},
            {"vehicle_id", vehicle_id},
            {"progress", body},
        };
        res.set_content(wrapper.dump(), "application/json");
    });

    server.Get("/gateway/ota/status", [this](const httplib::Request&, httplib::Response& res) {
        const auto profile = identity_manager_.current_profile();
        const std::string vehicle_id = profile.vehicle_id.empty()
            ? cloud_profile_client_.load_profile().value("vehicle_id", "")
            : profile.vehicle_id;
        auto body = ota_runtime_.get_status(vehicle_id);
        nlohmann::json wrapper = {
            {"success", true},
            {"service", "aegisdrive-gateway-cpp"},
            {"source", "GATEWAY_REPORTED"},
            {"vehicle_id", vehicle_id},
            {"status", body},
        };
        res.set_content(wrapper.dump(), "application/json");
    });

    server.Post("/gateway/v2x/evaluate", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(nlohmann::json({{"success", false}, {"decision", "REJECTED"}, {"reason_code", error.reason_code}, {"source", "GATEWAY_REPORTED"}}).dump(), "application/json");
            return;
        }
        auto body = gateway_v2x_evaluate(*payload);
        res.status = body.value("http_status", 200);
        res.set_content(body.dump(), "application/json");
    });

    server.Get("/health", [](const httplib::Request&, httplib::Response& res) {
        nlohmann::json body = {
            {"service", "aegisdrive-gateway-cpp"},
            {"status", "ok"},
            {"decision", "ALLOW"},
            {"risk_level", "LOW"},
            {"policy_id", "phase12.10-health-v1"},
            {"reason_code", "healthy"},
            {"failure_reason", nullptr},
            {"evidence_required", false},
            {"evidence_id", nullptr},
            {"anchor_status", "NOT_REQUIRED"},
            {"tx_hash", nullptr},
            {"block_number", nullptr},
            {"trace_id", "health-trace"},
            {"request_id", "health-request"},
        };
        res.set_content(body.dump(), "application/json");
    });

    server.Post("/api/v1/gateway/ota/verify-install", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.10-input-validation-v1", error.reason_code, error.failure_reason, "", "").dump(), "application/json");
            return;
        }
        if (!SafeJson::require_string_field(*payload, "request_id", error) ||
            !SafeJson::require_string_field(*payload, "vehicle_id", error) ||
            !SafeJson::require_object_field(*payload, "campaign", error) ||
            !SafeJson::require_object_field(*payload, "manifest", error) ||
            !SafeJson::require_object_field(*payload, "ecu_state", error)) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.10-input-validation-v1", error.reason_code, error.failure_reason, payload->value("request_id", ""), payload->value("trace_id", "")).dump(), "application/json");
            return;
        }
        DecisionResult result = evaluate_verify_install(*payload);
        res.set_content(GatewayResponseMapper::success(result, (*payload)["request_id"].get<std::string>(), payload->value("trace_id", "")).dump(), "application/json");
    });

    server.Post("/api/v1/gateway/ota/install", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.11-input-validation-v1", error.reason_code, error.failure_reason, "", "").dump(), "application/json");
            return;
        }
        if (!SafeJson::require_string_field(*payload, "request_id", error) ||
            !SafeJson::require_string_field(*payload, "trace_id", error) ||
            !SafeJson::require_string_field(*payload, "vehicle_id", error) ||
            !SafeJson::require_string_field(*payload, "gateway_id", error) ||
            !SafeJson::require_string_field(*payload, "release_id", error) ||
            !SafeJson::require_string_field(*payload, "cloud_api_url", error) ||
            !SafeJson::require_string_field(*payload, "access_token", error) ||
            !SafeJson::require_string_field(*payload, "expected_plaintext_hash", error) ||
            !SafeJson::require_string_field(*payload, "encryption_mode", error) ||
            !SafeJson::require_object_field(*payload, "campaign", error) ||
            !SafeJson::require_object_field(*payload, "manifest", error) ||
            !SafeJson::require_object_field(*payload, "ecu_state", error)) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.11-input-validation-v1", error.reason_code, error.failure_reason, payload->value("request_id", ""), payload->value("trace_id", "")).dump(), "application/json");
            return;
        }
        // Refresh the cloud profile before checking binding_active(). The
        // profile has a 5-minute freshness window; without a refresh, install
        // requests that arrive after the window expires are rejected with
        // PROFILE_STALE even though the binding is actually ACTIVE on the
        // cloud side. refresh_profile() is a cheap GET /gateways/{id}/profile.
        identity_manager_.refresh_profile();
        if (!identity_manager_.binding_active()) {
            const auto profile = identity_manager_.current_profile();
            const auto reason = identity_manager_.binding_block_reason();
            nlohmann::json body = {
                {"service", "aegisdrive-gateway-cpp"},
                {"status", "PENDING_BINDING"},
                {"decision", "REJECT"},
                {"reason_code", reason},
                {"binding_guard", "BINDING_NOT_ACTIVE"},
                {"failure_reason", profile.profile_sync_status},
                {"simulator_install_called", false},
                {"evidence", {{"event_type", "OTA_INSTALL_RESULT"}, {"domain", "OTA"}, {"vehicle_id", payload->value("vehicle_id", "")}, {"gateway_id", payload->value("gateway_id", "")}, {"decision", "DENY"}, {"reason_code", reason}}},
                {"http_status", 409},
            };
            body["evidence_upload_status"] = upload_gateway_evidence(profile.cloud_base_url, body["evidence"]);
            res.status = 409;
            res.set_content(body.dump(), "application/json");
            return;
        }
        const auto profile = identity_manager_.current_profile();
        std::string guard_reason;
        if (payload->value("vehicle_id", "") != profile.vehicle_id) {
            guard_reason = "VEHICLE_MISMATCH";
        } else if (payload->value("gateway_id", "") != profile.gateway_id) {
            guard_reason = "GATEWAY_MISMATCH";
        } else {
            const auto& campaign = payload->at("campaign");
            const auto& manifest = payload->at("manifest");
            const auto campaign_vehicle = campaign.value("vehicle_id", campaign.value("target_vehicle_id", ""));
            const auto manifest_vehicle = manifest.value("vehicle_id", manifest.value("target_vehicle_id", ""));
            if (!campaign_vehicle.empty() && campaign_vehicle != profile.vehicle_id) {
                guard_reason = "TARGET_VEHICLE_MISMATCH";
            } else if (!manifest_vehicle.empty() && manifest_vehicle != profile.vehicle_id) {
                guard_reason = "TARGET_VEHICLE_MISMATCH";
            }
        }
        if (!guard_reason.empty()) {
            nlohmann::json body = {
                {"service", "aegisdrive-gateway-cpp"},
                {"status", "DENIED"},
                {"decision", "REJECT"},
                {"reason_code", guard_reason},
                {"failure_reason", "OTA request is outside verified gateway binding"},
                {"simulator_install_called", false},
                {"evidence", {{"event_type", "OTA_INSTALL_RESULT"}, {"domain", "OTA"}, {"vehicle_id", payload->value("vehicle_id", "")}, {"gateway_id", payload->value("gateway_id", "")}, {"decision", "DENY"}, {"reason_code", guard_reason}}},
                {"http_status", 403},
            };
            body["evidence_upload_status"] = upload_gateway_evidence(profile.cloud_base_url, body["evidence"]);
            res.status = 403;
            res.set_content(body.dump(), "application/json");
            return;
        }
        auto body = ota_runtime_.install(*payload, profile);
        res.status = body.value("http_status", 200);
        res.set_content(body.dump(), "application/json");
    });

    server.Post("/api/v1/gateway/signals/evaluate", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.10-input-validation-v1", error.reason_code, error.failure_reason, "", "").dump(), "application/json");
            return;
        }
        if (!SafeJson::require_string_field(*payload, "request_id", error) ||
            !SafeJson::require_string_field(*payload, "vehicle_id", error) ||
            !SafeJson::require_array_field(*payload, "signals", error)) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.10-input-validation-v1", error.reason_code, error.failure_reason, payload->value("request_id", ""), payload->value("trace_id", "")).dump(), "application/json");
            return;
        }
        DecisionResult result = evaluate_signals(*payload);
        res.set_content(GatewayResponseMapper::success(result, (*payload)["request_id"].get<std::string>(), payload->value("trace_id", "")).dump(), "application/json");
    });

    server.Post("/api/v1/gateway/context/evaluate", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.10-input-validation-v1", error.reason_code, error.failure_reason, "", "").dump(), "application/json");
            return;
        }
        if (!SafeJson::require_string_field(*payload, "request_id", error) ||
            !SafeJson::require_string_field(*payload, "vehicle_id", error)) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.10-input-validation-v1", error.reason_code, error.failure_reason, payload->value("request_id", ""), payload->value("trace_id", "")).dump(), "application/json");
            return;
        }
        DecisionResult result = evaluate_context(*payload);
        res.set_content(GatewayResponseMapper::success(result, (*payload)["request_id"].get<std::string>(), payload->value("trace_id", "")).dump(), "application/json");
    });

    server.Post("/api/v1/gateway/digital-key/request", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("p0-digital-key-input-v1", error.reason_code, error.failure_reason, "", "").dump(), "application/json");
            return;
        }
        // P0-3: The client MUST NOT self-report authorization status / scopes /
        // valid_until / revoked. These fields are server-authoritative and
        // come exclusively from the Cloud API gateway profile snapshot. If the
        // payload contains an "authorization" object carrying any of these
        // fields, the request is rejected as a client-self-report attempt.
        if (payload->contains("authorization") && payload->at("authorization").is_object()) {
            const auto& client_auth = payload->at("authorization");
            const bool self_reported =
                client_auth.contains("status") ||
                client_auth.contains("scopes") ||
                client_auth.contains("valid_until") ||
                client_auth.contains("valid_from") ||
                client_auth.contains("revoked");
            if (self_reported) {
                nlohmann::json body = GatewayResponseMapper::success(DecisionResult{}, payload->value("request_id", ""), payload->value("trace_id", ""));
                body["decision"] = "DENY";
                body["status"] = "DENIED";
                body["reason_code"] = "CLIENT_SELF_REPORTED_AUTHORIZATION";
                body["failure_reason"] = "digital key authorization must come from the server profile, not the request body";
                body["simulator_called"] = false;
                body["authorization_source"] = "REJECTED_CLIENT_SELF_REPORT";
                body["evidence"] = {{"event_type", "DIGITAL_KEY_DECISION"}, {"domain", "DIGITAL_KEY"}, {"vehicle_id", payload->value("vehicle_id", "")}, {"gateway_id", payload->value("gateway_id", "")}, {"decision", "DENY"}, {"reason_code", "CLIENT_SELF_REPORTED_AUTHORIZATION"}};
                body["evidence_upload_status"] = upload_gateway_evidence(identity_manager_.profile().cloud_base_url, body["evidence"]);
                res.status = 403;
                res.set_content(body.dump(), "application/json");
                return;
            }
        }

        // Client may ONLY submit: key_id / authorization_id, vehicle_id,
        // gateway_id, action, nonce, timestamp, signature. Authorization
        // state is resolved from the Cloud profile snapshot below.
        const auto client_key_id = payload->value("key_id", payload->value("authorization_id", ""));
        const auto client_vehicle_id = payload->value("vehicle_id", "");
        const auto client_gateway_id = payload->value("gateway_id", "");
        const auto client_action = payload->value("action", "");

        // Load the Cloud-authoritative gateway profile. This is the signed
        // authorization snapshot per P0-3 requirement.
        auto profile = cloud_profile_client_.load_profile();

        const auto deny = [&](const std::string& reason, int status = 403) {
            nlohmann::json body = GatewayResponseMapper::success(DecisionResult{}, payload->value("request_id", ""), payload->value("trace_id", ""));
            body["decision"] = "DENY";
            body["status"] = status == 409 ? "PENDING_BINDING" : "DENIED";
            body["reason_code"] = reason;
            body["failure_reason"] = "digital key request rejected by server-authoritative authorization";
            body["simulator_called"] = false;
            body["authorization_source"] = "CLOUD_PROFILE";
            body["evidence"] = {{"event_type", "DIGITAL_KEY_DECISION"}, {"domain", "DIGITAL_KEY"}, {"vehicle_id", client_vehicle_id}, {"gateway_id", client_gateway_id}, {"decision", "DENY"}, {"reason_code", reason}};
            body["evidence_upload_status"] = upload_gateway_evidence(profile.value("cloud_base_url", ""), body["evidence"]);
            res.status = status;
            res.set_content(body.dump(), "application/json");
        };

        if (!cloud_profile_client_.profile_active(profile)) {
            deny("PROFILE_NOT_ACTIVE", 409);
            return;
        }
        if (!client_vehicle_id.empty() && client_vehicle_id != profile.value("vehicle_id", "")) {
            deny("AUTH_VEHICLE_MISMATCH");
            return;
        }
        if (!client_gateway_id.empty() && client_gateway_id != profile.value("gateway_id", "")) {
            deny("AUTH_GATEWAY_MISMATCH");
            return;
        }

        // Resolve the server-authoritative Digital Key grant. find_grant
        // already enforces: type == DIGITAL_KEY, status == ACTIVE, revoked ==
        // false, chain_confirmed == true, valid_until in the future, and
        // key_id selector match.
        auto grant = cloud_profile_client_.find_grant(profile, "DIGITAL_KEY", client_key_id);
        if (grant.empty()) {
            deny("AUTHORIZATION_NOT_FOUND");
            return;
        }

        // Build the DigitalKeyRequest from server-supplied fields. The client
        // cannot influence status / scopes / valid_until / revoked.
        std::vector<std::string> scopes;
        for (const auto& scope : grant.value("actions", grant.value("scopes", nlohmann::json::array()))) {
            if (scope.is_string()) scopes.push_back(scope.get<std::string>());
        }
        const auto server_vehicle_id = grant.value("vehicle_id", profile.value("vehicle_id", ""));
        const auto server_gateway_id = grant.value("gateway_id", profile.value("gateway_id", ""));
        const auto server_subject_id = grant.value("subject_id", "");
        const auto server_auth_id = grant.value("authorization_id", grant.value("grant_id", ""));
        const auto server_status = grant.value("status", "ACTIVE");
        const auto server_valid_until = static_cast<std::time_t>(grant.value("valid_until_epoch", 0LL));
        const auto server_valid_from = static_cast<std::time_t>(grant.value("valid_from_epoch", 0LL));
        const bool server_revoked = grant.value("revoked", false);

        DigitalKeyRequest request{
            server_auth_id,
            server_status,
            server_subject_id,
            server_subject_id,
            server_vehicle_id,
            server_vehicle_id,
            server_gateway_id,
            server_gateway_id,
            client_action,
            profile.value("binding_status", "ACTIVE"),
            scopes,
            server_valid_from,
            server_valid_until,
            server_revoked,
        };

        // Enforce scope match server-side. The policy engine also checks this,
        // but we double-check here so the Evidence reflects the server-side
        // scope set, not the client-reported action.
        if (!client_action.empty()) {
            bool action_allowed = false;
            for (const auto& s : scopes) {
                if (s == client_action) { action_allowed = true; break; }
            }
            if (!action_allowed) {
                deny("SCOPE_DENIED");
                return;
            }
        }

        DecisionResult result = digital_key_engine_.evaluate(request, std::time(nullptr));
        nlohmann::json body = GatewayResponseMapper::success(result, payload->value("request_id", ""), payload->value("trace_id", ""));
        body["authorization_source"] = "CLOUD_PROFILE";
        body["authorization_grant_id"] = grant.value("grant_id", "");
        body["authorization_key_id"] = grant.value("key_id", "");
        body["authorization_scopes"] = scopes;
        body["evidence"] = {{"event_type", "DIGITAL_KEY_DECISION"}, {"domain", "DIGITAL_KEY"}, {"vehicle_id", request.vehicle_id}, {"gateway_id", request.gateway_id}, {"decision", result.decision}, {"reason_code", result.reason_code}, {"authorization_source", "CLOUD_PROFILE"}, {"grant_id", grant.value("grant_id", "")}};
        if (result.decision == "ALLOW") {
            VehicleSimClient sim;
            auto sim_result = sim.lock_unlock(request.vehicle_id, request.action);
            body["simulator_result"] = sim_result.status;
            if (sim_result.status == "SIMULATOR_UNAVAILABLE" || sim_result.status == "FAILED") {
                body["decision"] = "FAILED";
                body["status"] = sim_result.status;
                body["reason_code"] = sim_result.status;
                body["failure_reason"] = sim_result.error;
                body["evidence"]["decision"] = "FAILED";
                body["evidence"]["reason_code"] = sim_result.status;
            }
        } else {
            body["simulator_called"] = false;
        }
        body["evidence_upload_status"] = upload_gateway_evidence(profile.value("cloud_base_url", ""), body["evidence"]);
        res.set_content(body.dump(), "application/json");
    });

    server.Post("/api/v1/gateway/v2x/evaluate", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("p0-v2x-input-v1", error.reason_code, error.failure_reason, "", "").dump(), "application/json");
            return;
        }
        V2XMessage message{
            payload->value("sender_id", ""),
            payload->value("message_hash", ""),
            payload->value("nonce", ""),
            parse_timestamp_seconds(payload->value("timestamp", "")),
            payload->value("sender_trusted", false),
            payload->value("sender_revoked", false),
            payload->value("support_count", 0),
            payload->value("threshold", 1),
            payload->value("ttl_expired", false),
        };
        if (!identity_manager_.binding_active()) {
            const auto profile = identity_manager_.current_profile();
            const auto reason = identity_manager_.binding_block_reason();
            nlohmann::json body = GatewayResponseMapper::success(DecisionResult{}, payload->value("request_id", ""), payload->value("trace_id", ""));
            body["decision"] = "REJECTED";
            body["status"] = "PENDING_BINDING";
            body["reason_code"] = reason;
            body["binding_guard"] = "BINDING_NOT_ACTIVE";
            body["failure_reason"] = profile.profile_sync_status;
            body["evidence"] = {{"event_type", "V2X_CANDIDATE_DECISION"}, {"domain", "V2X"}, {"vehicle_id", profile.vehicle_id}, {"gateway_id", profile.gateway_id}, {"decision", "REJECTED"}, {"reason_code", reason}};
            body["evidence_upload_status"] = upload_gateway_evidence(profile.cloud_base_url, body["evidence"]);
            res.status = 409;
            res.set_content(body.dump(), "application/json");
            return;
        }
        DecisionResult result = v2x_engine_.evaluate(message, std::time(nullptr));
        auto snapshot = v2x_engine_.candidate_state(message.message_hash);
        nlohmann::json body = GatewayResponseMapper::success(result, payload->value("request_id", ""), payload->value("trace_id", ""));
        body["candidate_state"] = {
            {"message_hash", snapshot.message_hash},
            {"risk_type", snapshot.risk_type},
            {"first_seen_at", snapshot.first_seen_at},
            {"last_seen_at", snapshot.last_seen_at},
            {"expires_at", snapshot.expires_at},
            {"support_count", snapshot.support_count},
            {"node_count", snapshot.node_count},
            {"threshold", snapshot.threshold},
            {"status", snapshot.status},
            {"reason_code", snapshot.reason_code},
            {"supporters", snapshot.supporters},
        };
        body["evidence"] = {{"event_type", "V2X_CANDIDATE_DECISION"}, {"domain", "V2X"}, {"vehicle_id", identity_manager_.profile().vehicle_id}, {"gateway_id", identity_manager_.profile().gateway_id}, {"decision", result.decision}, {"reason_code", result.reason_code}, {"candidate_state", body["candidate_state"]}};
        body["evidence_upload_status"] = upload_gateway_evidence(identity_manager_.profile().cloud_base_url, body["evidence"]);
        res.set_content(body.dump(), "application/json");
    });

    server.Get("/api/v1/gateway/profile", [this](const httplib::Request&, httplib::Response& res) {
        res.set_content(identity_manager_.profile_json().dump(), "application/json");
    });

    server.Post("/api/v1/gateway/evidence/events", [this](const httplib::Request& req, httplib::Response& res) {
        ValidationError error;
        auto payload = SafeJson::parse(req.body, error);
        if (!payload) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.10-input-validation-v1", error.reason_code, error.failure_reason, "", "").dump(), "application/json");
            return;
        }
        if (!SafeJson::require_string_field(*payload, "request_id", error) ||
            !SafeJson::require_string_field(*payload, "trace_id", error) ||
            !SafeJson::require_string_field(*payload, "vehicle_id", error) ||
            !SafeJson::require_string_field(*payload, "gateway_id", error) ||
            !SafeJson::require_string_field(*payload, "event_type", error) ||
            !SafeJson::require_string_field(*payload, "domain", error) ||
            !SafeJson::require_string_field(*payload, "risk_level", error) ||
            !SafeJson::require_string_field(*payload, "payload_hash", error)) {
            res.status = 400;
            res.set_content(GatewayResponseMapper::error("phase12.10-input-validation-v1", error.reason_code, error.failure_reason, payload->value("request_id", ""), payload->value("trace_id", "")).dump(), "application/json");
            return;
        }
        DecisionResult result = create_evidence(*payload);
        res.set_content(GatewayResponseMapper::success(result, (*payload)["request_id"].get<std::string>(), (*payload)["trace_id"].get<std::string>()).dump(), "application/json");
    });

    server.Get("/api/v1/gateway/context/latest", [this](const httplib::Request&, httplib::Response& res) {
        res.set_content(latest_context_response().dump(), "application/json");
    });

    server.Get("/api/v1/gateway/risks", [this](const httplib::Request& req, httplib::Response& res) {
        std::size_t limit = 50;
        if (req.has_param("limit")) {
            limit = static_cast<std::size_t>(std::stoul(req.get_param_value("limit")));
        }
        res.set_content(risks_response(limit).dump(), "application/json");
    });
}

nlohmann::json GatewayApiRoutes::gateway_profile_response() const {
    auto profile = cloud_profile_client_.load_profile();
    profile["success"] = true;
    profile["service"] = "aegisdrive-gateway-cpp";
    profile["source"] = "GATEWAY_REPORTED";
    profile["profile_age_ms"] = cloud_profile_client_.profile_age_ms();
    profile["digital_key_runtime"] = digital_key_runtime_client_.readonly_summary();
    profile["v2x_runtime"] = v2x_runtime_client_.readonly_summary();
    return profile;
}

nlohmann::json GatewayApiRoutes::gateway_digital_key_evaluate(const nlohmann::json& payload) {
    auto profile = cloud_profile_client_.load_profile();
    const auto deny = [&](const std::string& reason, int status = 403) {
        auto body = nlohmann::json{
            {"success", false},
            {"decision", "DENY"},
            {"status", "DENIED"},
            {"reason_code", reason},
            {"binding_status", profile.value("binding_status", "UNKNOWN")},
            {"identity_status", profile.value("identity_status", "UNKNOWN")},
            {"authorization_status", "DENIED"},
            {"source", "GATEWAY_REPORTED"},
            {"simulator_called", false},
            {"evidence_event", evidence_event("DIGITAL_KEY_DECISION", profile, "DENY", reason)},
            {"http_status", status},
        };
        body["evidence_upload_status"] = upload_gateway_evidence(profile.value("cloud_base_url", ""), body["evidence_event"]);
        return body;
    };
    if (!cloud_profile_client_.profile_active(profile)) return deny("PROFILE_NOT_ACTIVE", 409);
    if (payload.value("vehicle_id", "") != profile.value("vehicle_id", "")) return deny("VEHICLE_MISMATCH");
    if (payload.value("gateway_id", "") != profile.value("gateway_id", "")) return deny("GATEWAY_MISMATCH");

    const auto key_id = payload.value("key_id", "");
    const auto action = payload.value("action", "");
    auto grant = cloud_profile_client_.find_grant(profile, "DIGITAL_KEY", key_id);
    if (grant.empty()) {
        for (const auto& candidate : profile.value("active_grants", nlohmann::json::array())) {
            if (candidate.value("type", "") != "DIGITAL_KEY" || candidate.value("key_id", "") != key_id) continue;
            if (candidate.value("revoked", false)) return deny("AUTH_REVOKED");
            if (candidate.value("valid_until_epoch", 0LL) > 0 && utc_now_epoch_seconds() > candidate.value("valid_until_epoch", 0LL)) return deny("AUTH_EXPIRED");
            if (!candidate.value("chain_confirmed", false)) return deny("CHAIN_NOT_CONFIRMED");
            if (candidate.value("status", "") != "ACTIVE") return deny("AUTH_NOT_ACTIVE");
        }
        return deny("AUTHORIZATION_NOT_FOUND");
    }
    bool action_allowed = false;
    for (const auto& item : grant.value("actions", nlohmann::json::array())) {
        if (item.is_string() && item.get<std::string>() == action) action_allowed = true;
    }
    if (!action_allowed) return deny("SCOPE_DENIED");

    auto body = nlohmann::json{
        {"success", true},
        {"decision", "ALLOW"},
        {"status", "ALLOWED"},
        {"reason_code", "DIGITAL_KEY_ALLOWED"},
        {"binding_status", profile.value("binding_status", "UNKNOWN")},
        {"identity_status", profile.value("identity_status", "UNKNOWN")},
        {"authorization_status", "ACTIVE"},
        {"grant_id", grant.value("grant_id", "")},
        {"source", "GATEWAY_REPORTED"},
        {"simulator_called", false},
        {"evidence_event", evidence_event("DIGITAL_KEY_DECISION", profile, "ALLOW", "DIGITAL_KEY_ALLOWED")},
        {"http_status", 200},
    };
    body["evidence_upload_status"] = upload_gateway_evidence(profile.value("cloud_base_url", ""), body["evidence_event"]);
    return body;
}

nlohmann::json GatewayApiRoutes::gateway_ota_install(const nlohmann::json& payload) {
    auto profile = cloud_profile_client_.load_profile();
    const auto deny = [&](const std::string& reason, int status = 403) {
        auto body = nlohmann::json{
            {"success", false},
            {"decision", "DENY"},
            {"status", "DENIED"},
            {"reason_code", reason},
            {"binding_status", profile.value("binding_status", "UNKNOWN")},
            {"identity_status", profile.value("identity_status", "UNKNOWN")},
            {"authorization_status", "DENIED"},
            {"source", "GATEWAY_REPORTED"},
            {"simulator_install_called", false},
            {"evidence_event", evidence_event("OTA_INSTALL_RESULT", profile, "DENY", reason)},
            {"http_status", status},
        };
        body["evidence_upload_status"] = upload_gateway_evidence(profile.value("cloud_base_url", ""), body["evidence_event"]);
        return body;
    };
    if (!cloud_profile_client_.profile_active(profile)) return deny("PROFILE_NOT_ACTIVE", 409);
    if (payload.value("vehicle_id", profile.value("vehicle_id", "")) != profile.value("vehicle_id", "")) return deny("VEHICLE_MISMATCH");
    if (payload.value("gateway_id", profile.value("gateway_id", "")) != profile.value("gateway_id", "")) return deny("GATEWAY_MISMATCH");
    auto grant = cloud_profile_client_.find_grant(profile, "OTA_INSTALL");
    if (grant.empty()) return deny("OTA_GRANT_NOT_FOUND");
    // manifest_hash, package_hash, merkle_root are OPTIONAL from the caller — the
    // Gateway fetches the authoritative manifest from the Cloud API and uses
    // those values. Hardcoded demo hashes are no longer required from Qt.
    SimulatorClient simulator_client;
    const auto state = simulator_client.get("/simulator/cockpit/state");
    if (!state.ok) return deny("SIMULATOR_UNAVAILABLE", 503);
    const auto vehicle = state.body.value("vehicle", nlohmann::json::object());
    const auto ota_state = state.body.value("ota", nlohmann::json::object());
    const auto speed = vehicle.value("speed", 0.0);
    const auto battery_soc = vehicle.value("battery_soc", 0.0);
    if (speed > 0.0) return deny("VEHICLE_MOVING", 409);
    if (battery_soc < 30.0) return deny("BATTERY_SOC_TOO_LOW", 409);

    const std::string cloud_api_url = profile.value("cloud_base_url", "");
    if (cloud_api_url.empty()) return deny("CLOUD_PROFILE_MISSING_BASE_URL", 502);

    httplib::Client cloud_client(cloud_api_url);
    cloud_client.set_connection_timeout(5, 0);
    cloud_client.set_read_timeout(15, 0);
    const auto release_id = payload.value("release_id", "");
    auto manifest_response = cloud_client.Get(("/api/v1/ota/releases/" + release_id + "/manifest").c_str());
    if (!manifest_response || manifest_response->status < 200 || manifest_response->status >= 300) {
        return deny("RELEASE_MANIFEST_UNAVAILABLE", 502);
    }

    nlohmann::json cloud_manifest;
    try {
        cloud_manifest = nlohmann::json::parse(manifest_response->body);
    } catch (...) {
        return deny("RELEASE_MANIFEST_INVALID", 502);
    }

    const std::string target_version = cloud_manifest.value("version", payload.value("target_version", ""));
    const std::string expected_plaintext_hash = cloud_manifest.value("plaintext_sha256", "");
    const std::string package_hash = cloud_manifest.value("package_hash", payload.value("package_hash", ""));
    const std::string merkle_root = cloud_manifest.value("merkle_root", payload.value("merkle_root", ""));
    if (target_version.empty() || expected_plaintext_hash.empty() || package_hash.empty() || merkle_root.empty()) {
        return deny("RELEASE_MANIFEST_INCOMPLETE", 502);
    }

    nlohmann::json real_payload = {
        {"request_id", payload.value("install_id", "qt-ota-install")},
        {"trace_id", payload.value("trace_id", "qt-ota-trace")},
        {"vehicle_id", profile.value("vehicle_id", "")},
        {"gateway_id", profile.value("gateway_id", "")},
        {"gateway_public_key", identity_manager_.profile().public_key},
        {"gateway_private_key_path", identity_manager_.profile().private_key_path},
        {"previous_public_key_fingerprint", identity_manager_.profile().previous_public_key_fingerprint},
        {"release_id", release_id},
        {"cloud_api_url", cloud_api_url},
        {"access_token", payload.value("access_token", "")},
        {"expected_plaintext_hash", expected_plaintext_hash},
        {"encryption_mode", cloud_manifest.value("encryption_mode", "PLAINTEXT")},
        {"campaign", {
            {"campaign_id", payload.value("campaign", nlohmann::json::object()).value("campaign_id", "")},
            {"package_type", "full"},
            {"base_version", ota_state.value("current_version", "")},
            {"target_version", target_version},
            {"publisher_id", cloud_manifest.value("publisher", payload.value("publisher_id", ""))},
            {"valid_until", cloud_manifest.value("valid_until", "2036-01-01T00:00:00Z")},
            {"vehicle_id", profile.value("vehicle_id", "")},
        }},
        {"manifest", {
            {"package_hash", package_hash},
            {"merkle_root", merkle_root},
            {"vehicle_id", profile.value("vehicle_id", "")},
        }},
        {"ecu_state", {
            {"current_version", ota_state.value("current_version", "")},
        }},
    };

    auto local_identity = identity_manager_.current_profile();
    const auto cloud_identity_value = profile.value("public_key", "");
    if (!cloud_identity_value.empty() && cloud_identity_value.rfind("AEGIS-ECDH-P256:", 0) != 0) {
        local_identity.previous_public_key_fingerprint = cloud_identity_value;
    }
    auto install_body = ota_runtime_.install(real_payload, local_identity);
    const bool ok = install_body.value("decision", "") == "ALLOW";
    const auto optional_install_value = [&](const char* key) -> nlohmann::json {
        return install_body.contains(key) ? install_body.at(key) : nlohmann::json(nullptr);
    };
    auto body = nlohmann::json{
        {"success", ok},
        {"ok", ok},
        {"decision", ok ? "ALLOW" : "DENY"},
        {"status", ok ? "INSTALL_SUCCESS" : install_body.value("status", "INSTALL_FAILED")},
        {"install_status", ok ? "INSTALL_SUCCESS" : install_body.value("install_status", "INSTALL_FAILED")},
        {"reason_code", ok ? "OTA_INSTALL_ALLOWED" : install_body.value("reason_code", "OTA_INSTALL_FAILED")},
        {"binding_status", profile.value("binding_status", "UNKNOWN")},
        {"identity_status", profile.value("identity_status", "UNKNOWN")},
        {"authorization_status", "ACTIVE"},
        {"grant_id", grant.value("grant_id", "")},
        {"source", "GATEWAY_REPORTED"},
        {"simulator_install_called", true},
        {"gateway_install_result", install_body},
        {"key_delivery_mode", optional_install_value("key_delivery_mode")},
        {"gateway_key_algorithm", optional_install_value("gateway_key_algorithm")},
        {"gateway_key_unwrap_status", optional_install_value("gateway_key_unwrap_status")},
        {"canonical_evidence_id", install_body.contains("canonical_evidence_id") ? install_body.at("canonical_evidence_id") : optional_install_value("evidence_id")},
        {"canonical_evidence_status", optional_install_value("canonical_evidence_status")},
        {"canonical_evidence_event_type", optional_install_value("canonical_evidence_event_type")},
        {"anchor_status", optional_install_value("anchor_status")},
        {"anchor_tx_hash", install_body.contains("anchor_tx_hash") ? install_body.at("anchor_tx_hash") : optional_install_value("tx_hash")},
        {"anchor_block_number", install_body.contains("anchor_block_number") ? install_body.at("anchor_block_number") : optional_install_value("block_number")},
        {"evidence_event", evidence_event("OTA_INSTALL_RESULT", profile, ok ? "ALLOW" : "DENY", ok ? "INSTALL_OK" : install_body.value("reason_code", "OTA_INSTALL_FAILED"))},
        {"http_status", ok ? 200 : 409},
    };
    body["evidence_upload_status"] = upload_gateway_evidence(profile.value("cloud_base_url", ""), body["evidence_event"]);
    body["wrapper_audit_status"] = body["evidence_upload_status"];
    body["wrapper_audit_error_code"] = body["wrapper_audit_status"] == "FAILED" ? nlohmann::json("WRAPPER_AUDIT_UPLOAD_FAILED") : nlohmann::json(nullptr);
    return body;
}

nlohmann::json GatewayApiRoutes::gateway_v2x_evaluate(const nlohmann::json& payload) {
    auto profile = cloud_profile_client_.load_profile();
    const auto reject = [&](const std::string& reason, int status = 403) {
        auto body = nlohmann::json{
            {"success", false},
            {"decision", "REJECTED"},
            {"status", "REJECTED"},
            {"reason_code", reason},
            {"binding_status", profile.value("binding_status", "UNKNOWN")},
            {"identity_status", profile.value("identity_status", "UNKNOWN")},
            {"authorization_status", "DENIED"},
            {"source", "GATEWAY_REPORTED"},
            {"evidence_event", evidence_event("V2X_CANDIDATE_DECISION", profile, "REJECTED", reason)},
            {"http_status", status},
        };
        body["evidence_upload_status"] = upload_gateway_evidence(profile.value("cloud_base_url", ""), body["evidence_event"]);
        return body;
    };
    if (!cloud_profile_client_.profile_active(profile)) return reject("PROFILE_NOT_ACTIVE", 409);
    const auto sender_id = payload.value("sender_id", "");
    auto grant = cloud_profile_client_.find_grant(profile, "V2X_SENDER", sender_id);
    if (grant.empty()) return reject("SENDER_UNTRUSTED");
    const auto nonce = payload.value("nonce", "");
    const auto timestamp = json_timestamp_seconds(payload);
    if (timestamp == 0 || std::llabs(utc_now_epoch_seconds() - timestamp) > 30) return reject("FRESHNESS_CHECK_FAILED");
    {
        std::lock_guard<std::mutex> lock(mutex_);
        if (nonce.empty() || runtime_seen_v2x_nonces_.count(nonce) > 0) return reject("REPLAY_DETECTED");
        runtime_seen_v2x_nonces_.insert(nonce);
    }
    const int support_count = payload.value("support_count", 1);
    const int threshold = payload.value("threshold", 2);
    const bool confirmed = support_count >= threshold;
    const auto decision = confirmed ? "CONFIRMED" : "CANDIDATE";
    const auto reason = confirmed ? "V2X_THRESHOLD_CONFIRMED" : "THRESHOLD_NOT_MET";
    auto body = nlohmann::json{
        {"success", true},
        {"decision", decision},
        {"status", decision},
        {"reason_code", reason},
        {"binding_status", profile.value("binding_status", "UNKNOWN")},
        {"identity_status", profile.value("identity_status", "UNKNOWN")},
        {"authorization_status", "ACTIVE"},
        {"grant_id", grant.value("grant_id", "")},
        {"source", "GATEWAY_REPORTED"},
        {"candidate_state", {{"sender_id", sender_id}, {"support_count", support_count}, {"threshold", threshold}, {"status", decision}}},
        {"evidence_event", evidence_event("V2X_CANDIDATE_DECISION", profile, decision, reason)},
        {"http_status", 200},
    };
    body["evidence_upload_status"] = upload_gateway_evidence(profile.value("cloud_base_url", ""), body["evidence_event"]);
    return body;
}

DecisionResult GatewayApiRoutes::evaluate_verify_install(const nlohmann::json& payload) const {
    OtaInstallPolicyGuard guard;
    const auto& campaign = payload.at("campaign");
    const auto& manifest = payload.at("manifest");
    const auto& ecu_state = payload.at("ecu_state");
    OtaInstallPolicyInput input{
        {
            campaign.value("package_type", "full"),
            ecu_state.value("current_version", ""),
            campaign.value("base_version", ""),
            campaign.value("target_version", ""),
            campaign.value("publisher_id", ""),
            campaign.value("valid_until", ""),
            manifest.value("package_hash", ""),
            campaign.value("revoked", false),
            parse_timestamp_seconds(campaign.value("valid_until", "")) < utc_now_epoch_seconds(),
        },
        manifest.value("merkle_root", ""),
    };
    DecisionResult result = guard.evaluate(input);
    result.evidence_id = "evd-verify-install";
    result.anchor_status = "PENDING";
    return result;
}

DecisionResult GatewayApiRoutes::evaluate_signals(const nlohmann::json& payload) {
    DecisionResult aggregate;
    aggregate.policy_id = "phase12.10-signal-risk-v1";
    aggregate.reason_code = "signals_allowed";
    aggregate.evidence_id = "evd-signals";
    aggregate.anchor_status = "PENDING";
    std::string vehicle_id = payload.value("vehicle_id", "VEHICLE_001");
    std::string gateway_id = payload.value("gateway_id", "GATEWAY_001");
    for (const auto& signal : payload.at("signals")) {
        SignalValue value{signal.value("value_type", signal.at("value").is_number() ? "number" : signal.at("value").is_boolean() ? "boolean" : "string"), signal.at("value").dump()};
        DecisionResult result = signal_engine_.evaluate(signal.value("path", ""), value, parse_timestamp_seconds(signal.value("timestamp", "")));
        if (result.decision != "ALLOW") {
            result.policy_id = "phase12.10-signal-risk-v1";
            result.reason_code = result.failure_reason;
            result.evidence_id = "evd-signal-risk";
            result.anchor_status = "PENDING";
            record_risk(result, vehicle_id, gateway_id, "signals", signal.value("source", payload.value("input_source", "SIGNALFABRIC")));
            return result;
        }
    }
    return aggregate;
}

DecisionResult GatewayApiRoutes::evaluate_context(const nlohmann::json& payload) {
    DecisionResult result;
    result.policy_id = "phase12.10-cross-domain-v1";
    result.reason_code = "context_allowed";
    result.evidence_id = "evd-context";
    result.anchor_status = "PENDING";

    GatewayContext context;
    context.vehicle_id = payload.value("vehicle_id", "VEHICLE_001");
    context.gateway_id = payload.value("gateway_id", "GATEWAY_001");
    const auto signal_snapshot = payload.value("signal_snapshot", nlohmann::json::object());
    context.vehicle_speed = signal_snapshot.value("Vehicle.Speed", 0.0);
    context.ota_status = signal_snapshot.value("Vehicle.AegisDrive.OTA.Status", "idle");
    context.ota_active_slot = payload.value("ecu_state", nlohmann::json::object()).value("active_slot", "A");
    context.digital_key_unlock = payload.value("digital_key_request", nlohmann::json::object()).value("action", "") == "unlock";
    context.road_hazard = payload.value("v2x_event", nlohmann::json::object()).value("road_hazard", "none");
    context.ota_install_result = payload.value("install_report", nlohmann::json::object()).value("status", "");
    context.manifest_package_hash = payload.value("campaign_manifest", nlohmann::json::object()).value("package_hash", "");
    context.attested_package_hash = payload.value("install_report", nlohmann::json::object()).value("package_hash", "");
    context.update_agent_recorded_install = payload.value("ota_install_record", nlohmann::json::object()).value("exists", false);

    CrossDomainConsistencyChecker checker;
    result.findings = checker.evaluate(context);
    if (!result.findings.empty()) {
        result.decision = "REJECT";
        result.risk_level = result.findings.front() == "v2x_signal_conflict" ? "HIGH" : "CRITICAL";
        result.reason_code = result.findings.front();
        result.failure_reason = result.findings.front();
        record_risk(result, context.vehicle_id, context.gateway_id, "cross_domain", payload.value("input_source", "VEHICLE_TWIN"));
    }

    {
        std::lock_guard<std::mutex> lock(mutex_);
        latest_context_ = context;
        has_context_ = true;
    }
    return result;
}

DecisionResult GatewayApiRoutes::create_evidence(const nlohmann::json& payload) {
    EvidenceEventFactory factory;
    EvidenceEventInput input{
        payload.at("request_id").get<std::string>(),
        payload.at("trace_id").get<std::string>(),
        payload.at("vehicle_id").get<std::string>(),
        payload.at("gateway_id").get<std::string>(),
        payload.at("event_type").get<std::string>(),
        payload.at("domain").get<std::string>(),
        payload.at("risk_level").get<std::string>(),
        payload.at("payload_hash").get<std::string>(),
    };
    std::lock_guard<std::mutex> lock(mutex_);
    EvidenceEventRecord record = factory.create(input, prev_event_hash_, payload.value("chain_online", false), payload_hashes_);
    if (!record.duplicate) {
        prev_event_hash_ = record.event_hash;
        payload_hashes_.push_back(input.payload_hash);
    }
    DecisionResult result;
    result.policy_id = "phase12.10-evidence-event-v1";
    result.reason_code = record.duplicate ? "duplicate_event" : "evidence_event_created";
    result.failure_reason = record.duplicate ? "duplicate payload hash rejected for re-anchor" : "";
    result.decision = record.duplicate ? "REJECT" : "ALLOW";
    result.risk_level = input.risk_level;
    result.evidence_id = record.evidence_id;
    result.anchor_status = record.anchor_status;
    result.tx_hash = record.tx_hash;
    result.block_number = record.block_number;
    result.evidence_required = true;
    return result;
}

nlohmann::json GatewayApiRoutes::latest_context_response() const {
    std::lock_guard<std::mutex> lock(mutex_);
    if (!has_context_) {
        return {
            {"service", "aegisdrive-gateway-cpp"},
            {"status", "empty"},
            {"context", nlohmann::json::object()},
        };
    }
    return {
        {"service", "aegisdrive-gateway-cpp"},
        {"status", "ok"},
        {"context", {
            {"context_id", "ctx-latest"},
            {"request_id", "latest"},
            {"trace_id", "latest"},
            {"vehicle_id", latest_context_.vehicle_id},
            {"gateway_id", latest_context_.gateway_id},
            {"input_source", "gateway-http"},
            {"input_protocol", "HTTP_JSON"},
            {"signal_snapshot", {
                {"Vehicle.Speed", latest_context_.vehicle_speed},
                {"Vehicle.AegisDrive.OTA.Status", latest_context_.ota_status},
            }},
            {"normalized_vehicle_state", {
                {"speed", latest_context_.vehicle_speed},
                {"ota_active_slot", latest_context_.ota_active_slot},
            }},
            {"security_action", latest_context_.digital_key_unlock ? "unlock_requested" : "observe"},
            {"identity_state", "PARTIAL"},
            {"authorization_state", "PARTIAL"},
            {"chain_trust_state", "PARTIAL"},
            {"risk_level", latest_context_.road_hazard == "high" ? "HIGH" : "LOW"},
            {"timestamp", utc_now_iso()},
        }},
    };
}

nlohmann::json GatewayApiRoutes::risks_response(std::size_t limit) const {
    std::lock_guard<std::mutex> lock(mutex_);
    nlohmann::json items = nlohmann::json::array();
    std::size_t start = risks_.size() > limit ? risks_.size() - limit : 0;
    for (std::size_t index = start; index < risks_.size(); ++index) {
        const auto& item = risks_[index];
        items.push_back({
            {"risk_id", item.risk_id},
            {"risk_type", item.risk_type},
            {"risk_level", item.risk_level},
            {"domain", item.domain},
            {"vehicle_id", item.vehicle_id},
            {"gateway_id", item.gateway_id},
            {"source", item.source},
            {"reason_code", item.reason_code},
            {"payload_hash", item.payload_hash},
            {"timestamp", item.timestamp},
            {"policy_id", item.policy_id},
            {"evidence_id", item.evidence_id},
            {"anchor_status", item.anchor_status},
        });
    }
    return {
        {"service", "aegisdrive-gateway-cpp"},
        {"status", "ok"},
        {"risks", items},
    };
}

void GatewayApiRoutes::record_risk(const DecisionResult& result, const std::string& vehicle_id, const std::string& gateway_id, const std::string& domain, const std::string& source) {
    std::lock_guard<std::mutex> lock(mutex_);
    risks_.push_back({
        "risk-" + std::to_string(risks_.size() + 1),
        result.reason_code.empty() ? result.failure_reason : result.reason_code,
        result.risk_level,
        domain,
        vehicle_id,
        gateway_id,
        source,
        result.reason_code,
        sha256_hex(result.failure_reason),
        utc_now_iso(),
        result.policy_id,
        result.evidence_id,
        result.anchor_status,
    });
}

}
