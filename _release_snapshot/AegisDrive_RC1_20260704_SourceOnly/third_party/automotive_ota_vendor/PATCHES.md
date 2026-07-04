# Patches & Adaptation Points

This document lists specific differences between the original code and the
AegisDrive adaptation, and points that require attention when upgrading the
upstream reference.

## Specific Differences

### ota_state_machine.py
- **Original** (`simulator/gateway/ota_agent.py`): The STATES dict and
  state-loop logic were embedded in the `OTAAgent` class alongside MQTT, CAN,
  and CP clients.
- **Adaptation**: Extracted the pure STATES dict and a standalone
  `OtaStateMachine` class. Removed all I/O: threading, MQTT publishing, CAN
  calls, CP gRPC.
- **Adaptation point**: If upstream adds new states, update both the STATES
  dict in `original/ota_state_machine.py` and the wrapper state mapping in
  `aegisdrive_subset/ota_install_state_machine.py`.

### ota_partition_model.py
- **Original** (`simulator/ecu/ecu_app.py`): The `slots` dict and `versions`
  dict were global module-level variables.
- **Adaptation**: Extracted into a class-based `OtaPartitionModel` with
  explicit methods for swapping, reading, and validating slots.
- **Adaptation point**: The original slot swapping happens in
  `handle_rpc("activate")`. If upstream changes the swap condition
  (e.g., adds a multi-slot model), update `swap_slots()` accordingly.

### ota_hash_verifier.py
- **Original** (`simulator/gateway/downloader.py` + `simulator/gateway/ota_agent.py`):
  SHA256 verification was split: downloader verified file hash; ota_agent
  verified the reconstructed V2 hash after delta patching.
- **Adaptation**: Unified into a single `OtaHashVerifier` class covering
  file-level SHA256. The AegisDrive wrapper adds manifest-hash, package-hash,
  merkle-root, and chunk-hash verification for AegisDrive's packaging.
- **Adaptation point**: If upstream adds new hash algorithms (e.g., BLAKE3),
  extend `original/ota_hash_verifier.py`; then add the corresponding wrapper
  method in `AegisOtaHashVerifier`.

### ota_rollback_model.py
- **Original**: Rollback was triggered inside `OTAAgent.flash_ecu()` by
  calling `set_state(STATES["ROLLED_BACK"])` when a flash failed.
- **Adaptation**: Extracted into a standalone `OtaRollbackModel` with
  `attempt_rollback()`. The AegisDrive wrapper adds `rollback_available` as a
  pre-check and `execute_rollback()` as the action.
- **Adaptation point**: The original only rolled back when flash failed. If
  upstream adds rollback-for-any-reason, mirror that in the wrapper.

### ota_install_preconditions.py
- **Original** (`simulator/gateway/ota_agent.py`): `check_preconditions()`
  read from `self.vehicle_state` and `self.manifest["policy"]`.
- **Adaptation**: Extracted into a standalone function. Takes `vehicle_state`
  and `policy` as explicit parameters (no implicit `self`).
- **Adaptation point**: If upstream adds new precondition checks (e.g., OTA
  temperature range, network quality), add them here.

## Version Tracking

| Upstream commit | Date       | AegisDrive action                         |
|-----------------|------------|-------------------------------------------|
| b543e34         | 2026-03-29 | Initial vendor subset extraction          |

## Gateway Boundary Note

All adaptation points above are **runtime mechanism** changes. The Gateway
security boundary (authorization, policy enforcement, audit logging) is NOT
implemented by these modules. The wrappers are purely an OTA execution engine.
