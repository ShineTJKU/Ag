from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]


def read(path: str) -> str:
    return (ROOT / path).read_text(encoding="utf-8")


def test_gateway_profile_pull_fail_is_fail_closed():
    header = read("apps/gateway-cpp/include/aegisdrive_gateway/gateway_identity_manager.hpp")
    source = read("apps/gateway-cpp/src/gateway_identity_manager.cpp")
    assert "profile_sync_status" in header
    assert "cloud_verified_binding_status" in header
    assert "profile_fresh_until" in header
    assert "binding_block_reason" in header
    assert "cloud_profile_verified" in source
    assert 'profile_.profile_sync_status = "PROFILE_STALE"' in source
    assert 'profile_.cloud_verified_binding_status = "CLOUD_UNVERIFIED"' in source
    assert 'profile_.last_profile_error = "CLOUD_PROFILE_UNAVAILABLE"' in source
    assert 'profile_.cloud_verified_binding_status == "ACTIVE"' in source


def test_ota_profile_guard_blocks_mismatched_vehicle_and_gateway():
    routes = read("apps/gateway-cpp/src/gateway_api_routes.cpp")
    runtime = read("apps/gateway-cpp/src/gateway_ota_runtime.cpp")
    assert "identity_manager_.binding_block_reason()" in routes
    assert "simulator_install_called" in routes
    assert '"VEHICLE_MISMATCH"' in routes
    assert '"GATEWAY_MISMATCH"' in routes
    assert '"TARGET_VEHICLE_MISMATCH"' in routes
    assert "ota_runtime_.install(*payload, profile)" in routes
    assert "const GatewayProfile& profile" in runtime
    assert "VehicleSimClient vehicle_sim" in runtime
    assert runtime.index('"VEHICLE_MISMATCH"') < runtime.index("VehicleSimClient vehicle_sim")
    assert runtime.index('"GATEWAY_MISMATCH"') < runtime.index("VehicleSimClient vehicle_sim")


def test_digital_key_profile_guard_blocks_before_simulator():
    routes = read("apps/gateway-cpp/src/gateway_api_routes.cpp")
    assert '"AUTH_VEHICLE_MISMATCH"' in routes
    assert '"AUTH_GATEWAY_MISMATCH"' in routes
    assert '"simulator_called"] = false' in routes
    assert routes.index('"AUTH_GATEWAY_MISMATCH"') < routes.index("sim.lock_unlock")
    assert routes.index('"simulator_called"] = false') < routes.index("sim.lock_unlock")


def test_v2x_candidate_pool_loads_and_persists_runtime_state():
    header = read("apps/gateway-cpp/include/aegisdrive_gateway/v2x_policy.hpp")
    source = read("apps/gateway-cpp/src/v2x_policy.cpp")
    test = read("apps/gateway-cpp/tests/test_v2x_policy.cpp")
    assert "load_from_file" in header
    assert "save_to_file" in header
    assert "prune_expired" in header
    assert "clear_candidates" in header
    assert "V2XPolicyEngine::V2XPolicyEngine()" in source
    assert "nonces_seen" in source
    assert "POOL_RECOVERY" in source
    assert "supporter == message.sender_id" in source
    assert "support_count == 1" in test
    assert "reload must preserve support_count" in test
    assert "candidate must expire after TTL reload" in test


def test_pending_receipt_recovery_has_confirm_failed_timeout_paths():
    source = read("apps/cloud-api-go/internal/http/handlers/evidence_extra.go")
    assert "recoverPendingReceipts" in source
    assert "getTransactionReceipt" in source
    assert "PENDING_RECEIPT_TIMEOUT" in source
    assert "RECEIPT_FAILED" in source
    assert "validReceiptBlockNumber(receipt.BlockNumber)" in source


def test_frontend_does_not_show_pending_or_api_failure_as_success():
    evidence = read("apps/console-web/src/api/evidence.ts")
    besu = read("apps/console-web/src/types/api/besu.ts")
    chain_store = read("apps/console-web/src/stores/chain.store.ts")
    fleet_store = read("apps/console-web/src/stores/fleet.store.ts")
    assert "TX_SUBMITTED: 'PENDING_RECEIPT'" in evidence
    assert "raw.tx_hash ? 'PENDING_RECEIPT' : 'BATCHED'" in evidence
    assert "'PENDING_RECEIPT'" in besu
    assert "connected: false" in chain_store
    assert "status: 'CRITICAL'" in fleet_store


if __name__ == "__main__":
    for name, fn in sorted(globals().items()):
        if name.startswith("test_") and callable(fn):
            fn()
            print(f"PASS {name}")
