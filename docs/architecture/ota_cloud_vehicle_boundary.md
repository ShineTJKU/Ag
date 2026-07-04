# OTA Cloud / Vehicle Boundary

## Purpose

This note defines the production boundary between Cloud, Gateway, Simulator / ECU, and Console Web for AegisDrive OTA.

## Cloud Responsibilities

Cloud owns release publishing and orchestration concerns:

1. Upload firmware release packages.
2. Generate `release_data_key` and encrypt package content with AES-256-GCM.
3. Store wrapped `release_data_key` as `release_default` protected by `OTAKeyWrapSecret`.
4. Publish, lock, revoke, and query releases.
5. Create and manage OTA campaigns.
6. Validate campaign / model / vehicle / gateway authorization.
7. Issue key grants by wrapping `release_data_key` with the requesting Gateway public key.
8. Record evidence and anchor evidence receipts.

Cloud does **not** own per-vehicle factual install runtime state, ECU rollback control, or simulator execution internals.

## Gateway Responsibilities

Gateway owns execution-side OTA delivery:

1. Request profile, manifest, chunks, and key grants.
2. Unwrap `wrapped_for_gateway_key` with the local private key.
3. Decrypt package chunks with `release_data_key`.
4. Verify chunk / package hash integrity.
5. Forward install payloads to Simulator / ECU.
6. Produce install result evidence and upload real receipts back to Cloud.

Gateway is the runtime authority for download, decrypt, verify, and install execution facts.

## Simulator / ECU Responsibilities

Simulator / ECU owns local platform behavior:

1. Install execution.
2. A/B slot switching.
3. Boot activation checks.
4. Local fallback / rollback.
5. Final install result production.

Cloud and Console Web must not present Simulator / ECU local control actions as Cloud-native product capabilities.

## Console Web Responsibilities

Console Web is a product control surface for:

1. Real release and campaign operations.
2. Real Gateway / install receipts returned by APIs.
3. Real evidence and anchor states.
4. Real error codes, reject reasons, `tx_hash`, and `block_number`.

Console Web must not display project planning, interface roadmaps, acceptance notes, or speculative state inference in formal product pages.

## Explicit Non-Goals For Formal Product UI

The following belong in docs or dev tools, not formal product screens:

1. `PLANNED` / `TARGET` / `RESERVED` planning cards.
2. Interface planning such as `/api/v1/ota/tasks`.
3. “Current support / future plan” report text.
4. Cloud-side retry / rollback task center concepts.
5. Per-vehicle factual state polling inferred by the Console.

## Product Rule

Formal Console pages may show only:

1. Real operations users can trigger.
2. Real backend states returned by APIs.
3. Real evidence and anchor receipts.
