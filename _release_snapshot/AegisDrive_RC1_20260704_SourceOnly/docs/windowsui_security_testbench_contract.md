# WindowsUI Security TestBench Contract

Status: PLANNED

The WindowsUI Security TestBench is not implemented in this repository. No placeholder UI should be treated as a completed security workbench.

Planned attack scenarios call Gateway APIs directly:

- OTA manifest tamper: expect `DENIED`, `manifest_mismatch`, Gateway evidence.
- OTA rollback: expect `DENIED`, rollback reason, no Vehicle Simulator install.
- OTA wrong vehicle/gateway: expect `VEHICLE_MISMATCH` or `GATEWAY_MISMATCH`, no slot write.
- Digital Key revoked or expired authorization: expect `DENY`, `simulator_called=false`.
- Digital Key wrong vehicle/gateway: expect profile guard denial and evidence.
- V2X replay: expect `REPLAY_DETECTED`.
- V2X fake emergency brake below threshold: expect `CANDIDATE`, not `CONFIRMED`.

Safety boundary:

- TestBench never writes database state directly to simulate protection success.
- TestBench success criteria come from Gateway response and Evidence Audit records.
