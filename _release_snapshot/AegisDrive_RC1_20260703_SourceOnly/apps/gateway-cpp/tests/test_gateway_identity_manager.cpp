#include "aegisdrive_gateway/gateway_identity_manager.hpp"

#include <filesystem>
#include <fstream>
#include <iostream>
#include <stdexcept>
#include <string>
#include <thread>

#include "../third_party/httplib.h"
#include "../third_party/json.hpp"

#if defined(_WIN32)
#include <stdlib.h>
#endif

namespace {

void set_env(const std::string& key, const std::string& value) {
#if defined(_WIN32)
    _putenv_s(key.c_str(), value.c_str());
#else
    setenv(key.c_str(), value.c_str(), 1);
#endif
}

void expect(bool condition, const std::string& message) {
    if (!condition) throw std::runtime_error(message);
}

std::filesystem::path temp_dir() {
    const auto dir = std::filesystem::temp_directory_path() / "aegisdrive-identity-tests";
    std::filesystem::create_directories(dir);
    return dir;
}

void write_profile(const std::filesystem::path& path, const std::string& cloud_url, const std::string& vehicle = "veh-001") {
    nlohmann::json profile = {
        {"gateway_id", "gw-001"},
        {"vehicle_id", vehicle},
        {"public_key_fingerprint", "fp-001"},
        {"private_key_path", (temp_dir() / "gateway.key").string()},
        {"cloud_base_url", cloud_url},
        {"binding_status", "ACTIVE"},
        {"cloud_verified_binding_status", "ACTIVE"},
        {"profile_sync_status", "SYNCED"},
        {"profile_fresh_until", 4102444800LL},
    };
    std::ofstream out(path, std::ios::trunc);
    out << profile.dump(2);
}

struct ProfileServer {
    httplib::Server server;
    std::thread thread;
    int port = 0;

    explicit ProfileServer(const nlohmann::json& data) {
        server.Get("/api/v1/gateways/gw-001/profile", [data](const httplib::Request&, httplib::Response& res) {
            res.set_content(nlohmann::json{{"data", data}}.dump(), "application/json");
        });
        port = server.bind_to_any_port("127.0.0.1");
        if (port <= 0) throw std::runtime_error("failed to bind profile server");
        thread = std::thread([this]() { server.listen_after_bind(); });
    }

    ~ProfileServer() {
        server.stop();
        if (thread.joinable()) thread.join();
    }

    std::string url() const {
        return "http://127.0.0.1:" + std::to_string(port);
    }
};

void test_pull_failure_fail_closed() {
    const auto path = temp_dir() / "stale-active.json";
    write_profile(path, "http://127.0.0.1:1");
    set_env("AEGIS_GATEWAY_PROFILE_PATH", path.string());
    set_env("AEGIS_GATEWAY_PROFILE_TTL_SECONDS", "300");
    aegisdrive::GatewayIdentityManager manager;
    manager.initialize();
    expect(!manager.binding_active(), "stale local ACTIVE must fail closed");
    expect(manager.binding_block_reason() == "CLOUD_PROFILE_UNAVAILABLE", "stale reason mismatch");
}

void test_cloud_statuses() {
    for (const auto& status : {"REVOKED", "PENDING_RECEIPT"}) {
        nlohmann::json data = {
            {"gateway_id", "gw-001"},
            {"vehicle_id", "veh-001"},
            {"public_key_fingerprint", "fp-001"},
            {"binding_status", status},
        };
        ProfileServer server(data);
        const auto path = temp_dir() / (std::string("status-") + status + ".json");
        write_profile(path, server.url());
        set_env("AEGIS_GATEWAY_PROFILE_PATH", path.string());
        aegisdrive::GatewayIdentityManager manager;
        manager.initialize();
        expect(!manager.binding_active(), std::string(status) + " must not be active");
    }
}

void test_vehicle_mismatch_and_active_match() {
    {
        nlohmann::json data = {
            {"gateway_id", "gw-001"},
            {"vehicle_id", "veh-002"},
            {"public_key_fingerprint", "fp-001"},
            {"binding_status", "ACTIVE"},
        };
        ProfileServer server(data);
        const auto path = temp_dir() / "vehicle-mismatch.json";
        write_profile(path, server.url(), "veh-001");
        set_env("AEGIS_GATEWAY_PROFILE_PATH", path.string());
        aegisdrive::GatewayIdentityManager manager;
        manager.initialize();
        expect(!manager.binding_active(), "vehicle mismatch must fail closed");
        expect(manager.binding_block_reason() == "PROFILE_VEHICLE_MISMATCH", "vehicle mismatch reason");
    }
    {
        nlohmann::json data = {
            {"gateway_id", "gw-001"},
            {"vehicle_id", "veh-001"},
            {"public_key_fingerprint", "fp-001"},
            {"binding_status", "ACTIVE"},
        };
        ProfileServer server(data);
        const auto path = temp_dir() / "active-match.json";
        write_profile(path, server.url(), "veh-001");
        set_env("AEGIS_GATEWAY_PROFILE_PATH", path.string());
        aegisdrive::GatewayIdentityManager manager;
        manager.initialize();
        expect(manager.binding_active(), "matching ACTIVE cloud profile must be active");
    }
}

}

int main() {
    try {
        test_pull_failure_fail_closed();
        test_cloud_statuses();
        test_vehicle_mismatch_and_active_match();
        std::cout << "PASS test_gateway_identity_manager\n";
        return 0;
    } catch (const std::exception& exc) {
        std::cerr << "FAIL test_gateway_identity_manager: " << exc.what() << "\n";
        return 1;
    }
}
