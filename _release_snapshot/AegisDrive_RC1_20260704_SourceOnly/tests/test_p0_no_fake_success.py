from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]


def read(path: str) -> str:
    return (ROOT / path).read_text(encoding="utf-8")


def test_gateway_evidence_factory_does_not_forge_anchor():
    source = read("apps/gateway-cpp/src/evidence_event_factory.cpp")
    assert 'record.anchor_status = "ANCHORED"' not in source
    assert 'record.tx_hash = "0x" + record.event_hash' not in source
    assert "record.block_number = 1" not in source
    assert 'record.anchor_status = "LOCAL_ONLY"' in source
    assert 'record.upload_status = "PENDING_UPLOAD"' in source


def test_cloud_batch_anchor_requires_receipt_block_before_anchored():
    source = read("apps/cloud-api-go/internal/http/handlers/evidence_extra.go")
    assert "validReceiptBlockNumber(receipt.BlockNumber)" in source
    assert 'anchorStatus = "ANCHORED"' in source
    assert 'anchorStatus = "PENDING_RECEIPT"' in source
    assert 'anchorStatus = "CHAIN_UNAVAILABLE"' in source
    assert '"status":           "ANCHORED"' not in source
    assert "validReceiptBlockNumber(receipt.BlockNumber)" in source


def test_recover_pending_chain_unavailable_is_not_pass():
    source = read("apps/cloud-api-go/internal/http/handlers/evidence_extra.go")
    assert 'skippedReason = "CHAIN_CLIENT_NOT_CONFIGURED"' in source
    assert '"anchored_batches":        anchoredBatches' in source
    assert 'overallStatus := "PARTIAL"' in source
    assert 'overallStatus = "PASS"' in source
    assert 'onChainStatus = "ANCHORED"' in source
    assert 'onChainStatus == "skipped"' not in source


def test_enrollment_requires_token_and_fingerprint():
    source = read("apps/cloud-api-go/internal/http/handlers/vehicle.go")
    assert "EnrollmentToken" in source
    assert "PublicKeyFingerprint" in source
    assert "TOKEN_INVALID" in source
    assert "TOKEN_EXPIRED" in source
    assert "TOKEN_ALREADY_USED" in source
    assert "GATEWAY_ID_CONFLICT" in source
    assert "BINDING_ALREADY_ACTIVE" in source
    assert 'bindingStatus = "PENDING_RECEIPT"' in source
    assert 'bindingStatus = "ACTIVE"' in source


def test_gateway_policy_engines_reject_p0_bypass_cases():
    digital_key = read("apps/gateway-cpp/src/digital_key_policy.cpp")
    assert "AUTH_REVOKED" in digital_key
    assert "AUTH_EXPIRED" in digital_key
    assert "VEHICLE_MISMATCH" in digital_key
    assert "GATEWAY_MISMATCH" in digital_key
    assert "SCOPE_DENIED" in digital_key
    assert 'result.decision = "ALLOW"' in digital_key

    v2x = read("apps/gateway-cpp/src/v2x_policy.cpp")
    assert "REPLAY_DETECTED" in v2x
    assert "FRESHNESS_CHECK_FAILED" in v2x
    assert "SENDER_REVOKED" in v2x
    assert 'result.decision = "CANDIDATE"' in v2x
    assert 'result.decision = "CONFIRMED"' in v2x


def test_frontend_does_not_display_tx_only_as_anchored():
    source = read("apps/console-web/src/api/evidence.ts")
    assert "PENDING_RECEIPT" in source
    assert "raw.tx_hash ? 'PENDING_RECEIPT' : 'BATCHED'" in source
    assert "CONFIRMED: 'ANCHORED'" not in source


def test_gateway_profile_enroll_does_not_upload_private_key():
    identity = read("apps/gateway-cpp/src/gateway_identity_manager.cpp")
    assert "AEGIS_GATEWAY_ENROLLMENT_TOKEN" in identity
    assert '"public_key_fingerprint"' in identity
    assert '"private_key_path"' in identity
    enroll_body = identity.split("nlohmann::json body = {", 1)[1].split("};", 1)[0]
    assert "private_key" not in enroll_body
    assert "pull_profile" in identity
    assert 'profile_.binding_status = "WAITING_GATEWAY"' in identity


def test_gateway_blocks_security_actions_when_binding_not_active():
    routes = read("apps/gateway-cpp/src/gateway_api_routes.cpp")
    assert "BINDING_NOT_ACTIVE" in routes
    assert "identity_manager_.binding_active()" in routes
    assert "/api/v1/gateway/digital-key/request" in routes
    assert "/api/v1/gateway/v2x/evaluate" in routes
    assert "PENDING_BINDING" in routes


def test_ota_installed_only_from_gateway_evidence_and_simulator():
    cloud = read("apps/cloud-api-go/internal/http/handlers/evidence.go")
    assert "applyGatewayEvidenceSideEffects" in cloud
    assert 'eventType != "OTA_INSTALL_RESULT"' in cloud
    assert 'reasonCode != "INSTALL_OK"' in cloud
    assert 'simulatorResult != "INSTALLED"' in cloud
    assert 'bindingStatus != "ACTIVE"' in cloud
    assert "ota_status = 'INSTALLED'" in cloud

    gateway = read("apps/gateway-cpp/src/gateway_ota_runtime.cpp")
    assert "VehicleSimClient" in gateway
    assert "OTA_INSTALL_RESULT" in gateway
    assert "INSTALL_OK" in gateway
    assert "simulator_result" in gateway
    assert "SIMULATOR_UNAVAILABLE" in gateway


def test_digital_key_calls_simulator_only_after_allow():
    routes = read("apps/gateway-cpp/src/gateway_api_routes.cpp")
    assert "digital_key_engine_.evaluate" in routes
    assert 'if (result.decision == "ALLOW")' in routes
    assert "sim.lock_unlock" in routes
    assert 'body["simulator_called"] = false' in routes
    policy = read("apps/gateway-cpp/src/digital_key_policy.cpp")
    assert "BINDING_NOT_ACTIVE" in policy


def test_v2x_candidate_pool_is_gateway_owned():
    header = read("apps/gateway-cpp/include/aegisdrive_gateway/v2x_policy.hpp")
    source = read("apps/gateway-cpp/src/v2x_policy.cpp")
    cloud = read("apps/cloud-api-go/internal/http/handlers/runtime.go")
    assert "V2XCandidateSnapshot" in header
    assert "std::map<std::string, V2XCandidateSnapshot> candidates_" in header
    assert "candidate.supporters.push_back" in source
    assert "candidate.support_count = static_cast<int>(candidate.supporters.size())" in source
    assert 'candidate.status = "CANDIDATE"' in source
    assert 'candidate.status = "CONFIRMED"' in source
    assert 'candidate.status = "EXPIRED"' in source
    assert "SupportCount: 1" not in cloud


def test_recover_pending_polls_pending_receipts():
    source = read("apps/cloud-api-go/internal/http/handlers/evidence_extra.go")
    assert "recoverPendingReceipts" in source
    assert "getTransactionReceipt" in source
    assert "status = 'PENDING_RECEIPT'" in source
    assert "PENDING_RECEIPT_TIMEOUT" in source
    assert "status = 'ANCHORED'" in source
    assert "status = 'FAILED'" in source


if __name__ == "__main__":
    for name, fn in sorted(globals().items()):
        if name.startswith("test_") and callable(fn):
            fn()
            print(f"PASS {name}")
