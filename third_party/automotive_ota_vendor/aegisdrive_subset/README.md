# AegisDrive OTA Vendor Subset

## Usage

Import the AegisDrive wrappers from `third_party.automotive_ota_vendor.aegisdrive_subset`:

```python
from third_party.automotive_ota_vendor.aegisdrive_subset import (
    AegisOtaPartitionModel,
    AegisOtaHashVerifier,
    AegisOtaRollbackModel,
    AegisOtaInstallStateMachine,
)
```

### AegisOtaPartitionModel

A/B slot partition model with AegisDrive naming conventions.

```python
partition = AegisOtaPartitionModel(current_version="2.1.0")
print(partition.active_slot)    # "A"
print(partition.inactive_slot)  # "B"
partition.set_target_version("2.2.0")
partition.activate()            # swaps A↔B
```

### AegisOtaHashVerifier

Multi-level hash verification covering manifest, package, Merkle tree,
and individual chunk hashes.

```python
verifier = AegisOtaHashVerifier()
verifier.verify_file("/tmp/firmware.bin", expected_sha256)
verifier.verify_merkle_root(chunk_hashes, expected_root)
```

### AegisOtaRollbackModel

Rollback check and execution integrated with the partition model.

```python
rollback = AegisOtaRollbackModel(partition)
rollback.snapshot_before_install()
# ... attempt install ...
if install_failed and rollback.rollback_available:
    ok, state = rollback.execute_rollback()
```

### AegisOtaInstallStateMachine

Simplified OTA install lifecycle: IDLE → INSTALLING → SUCCESS/FAILED/ROLLED_BACK.

```python
sm = AegisOtaInstallStateMachine()
sm.start_install()
# ... perform install steps ...
sm.mark_success()
print(sm.state)  # "SUCCESS"
```

## Gateway Boundary

These wrappers provide OTA runtime mechanisms only. They do NOT make
security decisions. OTA authorization remains a Gateway decision based
on Cloud profile and active grants.
