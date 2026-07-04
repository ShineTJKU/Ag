# Modifications by AegisDrive

This document records what AegisDrive changed from the original CagriCatik
Automotive-OTA source code.

## Structural Changes

1. **Extracted from monolith to modules**: The original code lived inside
   Docker simulator services (`simulator/gateway/ota_agent.py`,
   `simulator/ecu/ecu_app.py`, `simulator/gateway/downloader.py`). AegisDrive
   extracted the pure runtime logic into self-contained modules under
   `original/`.

2. **Removed simulator infrastructure**: CAN bus RPC, MQTT listeners, Docker
   orchestration, Control Plane gRPC clients, trace loggers, and bsdiff4
   patching were stripped, as AegisDrive provides its own communication layer.

3. **Wrapped under AegisDrive namespace**: Each original module has a
   corresponding wrapper class in `aegisdrive_subset/` that adds
   AegisDrive-specific partition naming, version tracking, and rollback policy
   without changing original semantics.

## Behavioral Changes

4. **Partition naming**: Original used raw `slots` dict; AegisDrive wrappers
   expose `active_slot`, `inactive_slot`, `current_version`, `target_version`
   as first-class attributes.

5. **State machine**: Original had 12 states (`IDLE`, `NOTIFIED`, `CONFIRMING`,
   ..., `ROLLED_BACK`). The AegisDrive subset preserves the full STATES dict in
   `original/` but the wrapper exposes a simplified install lifecycle:
   `IDLE → INSTALLING → SUCCESS / FAILED / ROLLED_BACK`.

6. **Hash verification**: Original combined both SHA256 file hash and Ed25519
   signature verification in one flow. AegisDrive splits these:
   `original/ota_hash_verifier.py` covers the raw hash logic; the
   `AegisOtaHashVerifier` wrapper adds `manifest_hash`, `package_hash`,
   `merkle_root`, and `chunk_hash` verification methods for AegisDrive's
   artifact packaging format.

7. **Rollback model**: Original rollback was triggered inside the flash ECU
   flow. AegisDrive separates rollback into its own model with
   `rollback_available` check and explicit `execute_rollback`.

## What Was NOT Changed

- Gateway boundaries: the wrappers provide OTA runtime mechanisms only; they
  do NOT make security decisions. OTA authorization is still a Gateway/Cloud
  concern.
- The original MIT License remains intact.
- No original code was modified in-place; all changes are additive through
  wrapper classes.
