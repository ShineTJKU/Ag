cmake_minimum_required(VERSION 3.16)
project(aegisdrive_gateway)
set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# MinGW assembler has a section-count limit on large translation units
# (e.g. gateway_ota_runtime.cpp). Use the big-obj format to lift it.
if(WIN32 AND CMAKE_CXX_COMPILER_ID STREQUAL "GNU")
  add_compile_options(-Wa,-mbig-obj)
  # Keep Explorer/CI execution independent of whichever MinGW runtime happens
  # to win PATH resolution (Git, MSYS2, or another toolchain). Without these
  # flags a mismatched libstdc++ can fail before main with 0xc0000139.
  add_link_options(-static-libgcc -static-libstdc++)
endif()

add_executable(aegisdrive_gateway
  src/main.cpp
  src/api_server.cpp
  src/campaign_policy_guard.cpp
  src/cloud_profile_client.cpp
  src/cross_domain_consistency_checker.cpp
  src/decision_result.cpp
  src/digital_key_runtime_client.cpp
  src/digital_key_policy.cpp
  src/ecu_slot_attestation_verifier.cpp
  src/evidence_event_factory.cpp
  src/evidence_policy.cpp
  src/gateway_api_routes.cpp
  src/gateway_http_server.cpp
  src/gateway_identity_manager.cpp
  src/gateway_ota_runtime.cpp
  src/gateway_response_mapper.cpp
  src/gateway_signing.cpp
  src/hash_utils.cpp
  src/ecdsa_p256_verify.cpp
  src/offline_dk_verifier.cpp
  src/offline_dk_receipt.cpp
  src/consumption_store.cpp
  src/ingress_client.cpp
  src/message_envelope.cpp
  src/ota_decryptor.cpp
  src/ota_install_policy_guard.cpp
  src/ota_runtime_client.cpp
  src/protocol/protocol_contract.cpp
  src/safe_json.cpp
  src/simulator_client.cpp
  src/signal_flood_detector.cpp
  src/signal_policy_engine.cpp
  src/signal_replay_detector.cpp
  src/signal_risk_detector.cpp
  src/time_utils.cpp
  src/vehicle_sim_client.cpp
  src/v2x_runtime_client.cpp
  src/v2x_policy.cpp
  src/vss_signal_validator.cpp
)
# linux_crypto.cpp requires OpenSSL (Linux/Docker only). On Windows the
# gateway uses BCrypt via gateway_signing.cpp and gateway_identity_manager.cpp.
if(NOT WIN32)
  target_sources(aegisdrive_gateway PRIVATE src/linux_crypto.cpp)
endif()
target_include_directories(aegisdrive_gateway PRIVATE include third_party)

if(WIN32)
  target_link_libraries(aegisdrive_gateway PRIVATE bcrypt ws2_32)
else()
  find_package(OpenSSL REQUIRED)
  target_link_libraries(aegisdrive_gateway PRIVATE OpenSSL::Crypto)
endif()

add_executable(aegisdrive_gateway_v2x_policy_tests
  tests/test_v2x_policy.cpp
  src/decision_result.cpp
  src/v2x_policy.cpp
)
target_include_directories(aegisdrive_gateway_v2x_policy_tests PRIVATE include third_party)

add_executable(aegisdrive_gateway_identity_tests
  tests/test_gateway_identity_manager.cpp
  src/gateway_identity_manager.cpp
  src/hash_utils.cpp
  src/protocol/protocol_contract.cpp
)
target_include_directories(aegisdrive_gateway_identity_tests PRIVATE include third_party)
if(NOT WIN32)
  target_sources(aegisdrive_gateway_identity_tests PRIVATE src/linux_crypto.cpp)
endif()

add_executable(aegisdrive_gateway_digital_key_tests
  tests/test_digital_key_policy.cpp
  src/digital_key_policy.cpp
  src/decision_result.cpp
)
target_include_directories(aegisdrive_gateway_digital_key_tests PRIVATE include third_party)

if(WIN32)
  target_link_libraries(aegisdrive_gateway_identity_tests PRIVATE bcrypt ws2_32)
else()
  find_package(OpenSSL REQUIRED)
  target_link_libraries(aegisdrive_gateway_identity_tests PRIVATE OpenSSL::Crypto)
endif()

add_executable(aegisdrive_gateway_evidence_hash_tests
  tests/test_evidence_hash_chain.cpp
  src/evidence_event_factory.cpp
  src/evidence_policy.cpp
  src/hash_utils.cpp
  src/protocol/protocol_contract.cpp
)
target_include_directories(aegisdrive_gateway_evidence_hash_tests PRIVATE include third_party)

add_executable(aegisdrive_gateway_evidence_policy_tests
  tests/test_evidence_policy.cpp
  src/evidence_policy.cpp
  src/hash_utils.cpp
  src/protocol/protocol_contract.cpp
)
target_include_directories(aegisdrive_gateway_evidence_policy_tests PRIVATE include third_party)

add_executable(aegisdrive_gateway_time_utils_tests
  tests/test_time_utils.cpp
  src/time_utils.cpp
)
target_include_directories(aegisdrive_gateway_time_utils_tests PRIVATE include third_party)

add_executable(aegisdrive_gateway_message_envelope_tests
  tests/test_message_envelope.cpp
  src/hash_utils.cpp
  src/message_envelope.cpp
)
target_include_directories(aegisdrive_gateway_message_envelope_tests PRIVATE include third_party)

# Protocol Contract v1 shared library parity tests — verifies the C++
# implementation produces byte-for-byte identical output to the Go shared
# library (apps/cloud-api-go/internal/protocol/).
add_executable(aegisdrive_gateway_protocol_contract_tests
  tests/test_protocol_contract.cpp
  src/protocol/protocol_contract.cpp
  src/hash_utils.cpp
)
target_include_directories(aegisdrive_gateway_protocol_contract_tests PRIVATE include third_party)

# ---- RM2-08C Offline Digital Key Verifier tests ----

# Dependency-free low-S ECDSA-P256 strict verifier (golden known-answer vectors).
add_executable(aegisdrive_gateway_ecdsa_p256_verify_tests
  tests/test_ecdsa_p256_verify.cpp
  src/ecdsa_p256_verify.cpp
)
target_include_directories(aegisdrive_gateway_ecdsa_p256_verify_tests PRIVATE include third_party)

# Protocol-vector digest conformance vs the Go reference (frozen golden).
add_executable(aegisdrive_gateway_offline_dk_verifier_tests
  tests/test_offline_dk_verifier.cpp
  src/offline_dk_verifier.cpp
  src/ecdsa_p256_verify.cpp
  src/hash_utils.cpp
)
target_include_directories(aegisdrive_gateway_offline_dk_verifier_tests PRIVATE include third_party)

# Frozen 8-step offline DK decision (identical reason codes to the Go reference).
add_executable(aegisdrive_gateway_offline_dk_decision_tests
  tests/test_offline_dk_decision.cpp
  src/offline_dk_verifier.cpp
  src/ecdsa_p256_verify.cpp
  src/hash_utils.cpp
)
target_include_directories(aegisdrive_gateway_offline_dk_decision_tests PRIVATE include third_party)

# GatewayReceipt generation.
add_executable(aegisdrive_gateway_offline_dk_receipt_tests
  tests/test_offline_dk_receipt.cpp
  src/offline_dk_receipt.cpp
  src/offline_dk_verifier.cpp
  src/ecdsa_p256_verify.cpp
  src/hash_utils.cpp
)
target_include_directories(aegisdrive_gateway_offline_dk_receipt_tests PRIVATE include third_party)


# RM2-08D durable, crash-safe local store for the offline DK ConsumptionLedger
# (atomic snapshot file + SHA-256 integrity footer; fail-closed on corruption).
add_executable(aegisdrive_gateway_consumption_store_tests
  tests/test_consumption_store.cpp
  src/consumption_store.cpp
  src/offline_dk_verifier.cpp
  src/ecdsa_p256_verify.cpp
  src/hash_utils.cpp
)
target_include_directories(aegisdrive_gateway_consumption_store_tests PRIVATE include third_party)

# Enable CTest discovery for all test executables (separate CMake test names).
enable_testing()
add_test(NAME ecdsa_p256_verify COMMAND $<TARGET_FILE:aegisdrive_gateway_ecdsa_p256_verify_tests>)
add_test(NAME offline_dk_verifier COMMAND $<TARGET_FILE:aegisdrive_gateway_offline_dk_verifier_tests>)
add_test(NAME offline_dk_decision COMMAND $<TARGET_FILE:aegisdrive_gateway_offline_dk_decision_tests>)
add_test(NAME offline_dk_receipt COMMAND $<TARGET_FILE:aegisdrive_gateway_offline_dk_receipt_tests>)
add_test(NAME consumption_store COMMAND $<TARGET_FILE:aegisdrive_gateway_consumption_store_tests>)
