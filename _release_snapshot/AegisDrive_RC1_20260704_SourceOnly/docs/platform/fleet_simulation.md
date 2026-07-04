# AegisDrive Fleet Simulation

Phase 12.12 uses a single-service multi-subject simulation by default.

Default mode:
- Cloud API maintains multiple vehicle and gateway subjects in MySQL.
- Each vehicle has a bound gateway identity and simulated live, OTA, and risk status.
- No extra gateway or vehicle twin containers are required for local development.

Advanced mode:
- A future compose override can map each `GATEWAY_00N` to an individual gateway container.
- Vehicle twin containers can be scaled in the same pattern.
- The Fleet API and Console Web topology are already shaped for this expansion.
