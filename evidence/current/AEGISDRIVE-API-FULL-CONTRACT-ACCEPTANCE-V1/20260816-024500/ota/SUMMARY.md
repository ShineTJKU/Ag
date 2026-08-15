# OTA Domain — API Contract Acceptance Summary (AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1)

Run: 20260816-024500 · Domain: ota · Service: cloud-api-go · Base: http://127.0.0.1:8100
Cards: evidence/current/AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1/20260816-024500/contract_cards/ota/
Probe log: evidence/current/AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1/20260816-024500/ota/PROBE_LOG.json

Coverage: 32 cards = 31 OTA routes (API-OTA-001..031) + API-GATEWAY-004 (execution-result ingress, OTA scope).
Canonical campaign states: DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED (otacampaignsvc, BINDING CARD-04).
/start routes through otacampaignsvc.Transition; SIMULATED execution provider is enforced (execution-result + execute-sim not registered in production router).

Coverage note: POST /api/v1/ota/ecus/execute-sim (SIMULATED_ECU_PROVIDER install execution) is deliberately NOT
registered in the production router (handler ExecuteSimulatedInstall remains for tests) — it is therefore not part of
the card set. The SIMULATED execution contract is enforced on the ingress side via API-GATEWAY-004
(execution_provider MUST be 'SIMULATED', else 422 UNEXPECTED_EXECUTION_PROVIDER).

## Route table

| API-ID | Method | Path | Verified | Notes |
|---|---|---|---|---|
| API-OTA-001 | GET | /api/v1/ota/releases/{release_id}/manifest | ✅ 200 / 404 | Raw manifest JSON (not envelope); public. |
| API-OTA-002 | POST | /api/v1/ota/suppliers/precheck-proposal | ⚠️ 403/503 | Gate fail-closed paths verified; ALLOW path needs signed SUPPLIER + eligibility. |
| API-OTA-003 | POST | /api/v1/ota/oem/approve | ⚠️ 403 | IDENTITY_TYPE_MISMATCH / AUTH_SIGNATURE_INVALID / RELEASE_MISMATCH verified; ALLOW path needs valid low-S sig + eligibility. |
| API-GATEWAY-004 | POST | /api/v1/gateway/execution-result | ⚠️ 401 | Gateway-signature required; success path needs enrolled signed gateway. |
| API-OTA-004 | POST | /api/v1/ota/releases/{release_id}/key-grant | ⚠️ 401 | Gateway-signature required; success path unreachable via API alone (see anomaly A4). |
| API-OTA-005 | GET | /api/v1/ota/releases/{release_id}/chunks/{index} | ⚠️ 401 | Gateway-signature required. |
| API-OTA-006 | POST | /api/v1/ota/releases/upload | ✅ 200 / 400 / 409 | Multipart upload verified incl. MinIO + DB rows. |
| API-OTA-007 | GET | /api/v1/ota/releases/ | ✅ 200 | |
| API-OTA-008 | GET | /api/v1/ota/releases/{release_id} | ✅ 200 / 404 | |
| API-OTA-009 | GET | /api/v1/ota/releases/{release_id}/chunks | ✅ 200 | |
| API-OTA-010 | POST | /api/v1/ota/releases/{release_id}/publish | ✅ 200 / 400 | State guard verified. |
| API-OTA-011 | POST | /api/v1/ota/releases/{release_id}/revoke | ✅ 200 / 400 | |
| API-OTA-012 | POST | /api/v1/ota/releases/{release_id}/anchor | ⚠️ 200 (FAILED) | Besu tx reverted; response/DB disagreement (see anomaly A1). |
| API-OTA-013 | DELETE | /api/v1/ota/releases/{release_id} | ✅ 200 | MinIO objects not cleaned (see anomaly A6). |
| API-OTA-014 | POST | /api/v1/ota/suppliers | ✅ 200 | |
| API-OTA-015 | POST | /api/v1/ota/oem/approvers | ✅ 200 | |
| API-OTA-016 | POST | /api/v1/ota/oem/release-proposals | ✅ 200 | |
| API-OTA-017 | POST | /api/v1/ota/ecus/bind-target | ✅ 200 BOUND | Server-side compatibility digest verified. |
| API-OTA-018 | POST | /api/v1/ota/ecus | ✅ 200 / 400 | Role/status enums verified. |
| API-OTA-019 | POST | /api/v1/ota/permits/pre-state | ⚠️ 403 | DENY CHECKPOINT_INVALID (no KERI checkpoint in acceptance DB). |
| API-OTA-020 | POST | /api/v1/ota/permits/issue | ⚠️ 503 | BLOCKED DEPENDENCY_UNAVAILABLE (pre-state unresolvable). |
| API-OTA-021 | POST | /api/v1/ota/access-grants | ⚠️ 200 | Model/vehicle scope OK incl. on-chain anchor; idempotency broken (see anomaly A3). |
| API-OTA-022 | GET | /api/v1/ota/campaigns | ✅ 200 | |
| API-OTA-023 | POST | /api/v1/ota/campaigns | ✅ 200 | Response status 'CREATED' vs DB 'DRAFT' (see anomaly A5). |
| API-OTA-024 | GET | /api/v1/ota/campaigns/{campaignId} | ✅ 200 / 404 | |
| API-OTA-025 | POST | /api/v1/ota/campaigns/{campaignId}/start | ✅ 200 / 409 / 404 | DRAFT->READY->RUNNING via Transition; 2nd start 409 (see anomaly A8). |
| API-OTA-026 | POST | /api/v1/ota/campaigns/{campaignId}/pause | ✅ 200 | Direct UPDATE bypasses Transition (see anomaly A7). |
| API-OTA-027 | POST | /api/v1/ota/campaigns/{campaignId}/revoke | ❌ 500 always | Writes non-canonical 'REVOKED' violating CHECK (see anomaly A2). |
| API-OTA-028 | POST | /api/v1/ota/campaigns/precheck | ✅ 200 / 400 | NOT_CHECKED honesty + persistence verified. |
| API-OTA-029 | GET | /api/v1/ota/campaigns/{campaignId}/ops-detail | ✅ 200 / 404 | |
| API-OTA-030 | GET | /api/v1/ota/campaigns/{campaignId}/tasks | ✅ 200 | Paging/filters/summary verified. |
| API-OTA-031 | POST | /api/v1/ota/campaigns/{campaignId}/actions | ⚠️ mixed | 400/409/200 verified; invalid transitions & missing campaign -> 500 (see anomaly A9). |

## Anomalies (behavior that contradicts code comments / docs / canonical contract)

- **A1 (API-OTA-012 anchor):** when the Besu ReleaseFirmware tx reverts (receipt 0x0), the handler returns 200 with
  `anchor_status=FAILED` + tx_hash but does NOT update `chain_anchors` (row stays `pending`, tx_hash NULL) nor
  `firmware_releases` (stays PUBLISHED). Response and DB disagree. Chain errors also leave the row `pending`.
- **A2 (API-OTA-027 campaign revoke):** the legacy endpoint writes `status='REVOKED'`, which violates
  `chk_ota_campaigns_status` (CHECK allows DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED). Every call returns
  500 INTERNAL_ERROR. The working path is POST /actions {action:REVOKE, reason} -> canonical CANCELLED (verified 200).
- **A3 (API-OTA-021 access-grants):** `grant_id = 'AG-' + unix-seconds` collides for grants created within the same
  second. INSERT IGNORE then silently swallows the PRIMARY KEY conflict — the second grant's DB row is lost while the
  response still returns 200 (and Besu GrantAccess anchors a phantom grant_id). Verified: two vehicle-scope calls in the
  same second returned 200; only one row persisted; the repeat call did NOT return `idempotent:true` (the pre-check
  missed because the first row was never inserted).
- **A4 (API-OTA-004 key-grant):** the handler's access-grant gate requires `ota_access_grants.scope='KEY_DECRYPT'`,
  but no API route ever creates that scope (CreateAccessGrant and StartCampaign write scope='OTA_INSTALL'). The
  key-grant success path is therefore unreachable through the API alone (always 403 AUTH_GATEWAY_MISMATCH at the grant
  gate), and the check runs BEFORE the plaintext `NOT_APPLICABLE` shortcut. Only direct DB provisioning can satisfy it.
- **A5 (API-OTA-023 create campaign):** response reports `status:'CREATED'` while the DB row is `DRAFT` and GET
  returns `DRAFT` (the column default is 'CREATED'; the handler response string is stale).
- **A6 (API-OTA-013 delete release):** MinIO objects (package.bin / manifest.json / checksums.json / chunks/*) are NOT
  deleted — storage leak. Also no audit row is written for the delete.
- **A7 (API-OTA-026 campaign pause):** the legacy /pause endpoint writes `status='PAUSED'` directly, bypassing
  otacampaignsvc.Transition — contradicts BINDING CARD-04 "single transition owner" (POST /actions PAUSE does use
  Transition). Pause works from ANY state (e.g. DRAFT).
- **A8 (API-OTA-025 start):** otacampaignsvc.Transition is idempotent for re-PUBLISH from READY / re-START from RUNNING,
  but the /start handler ALWAYS calls PUBLISH first, so a second /start on a RUNNING campaign fails with 409
  CAMPAIGN_STATE "failed to publish campaign" — the intended retry-safety is unreachable via this endpoint.
- **A9 (API-OTA-031 actions):** otacampaignsvc.TransitionError is not mapped to 409 and the campaign-load error is not
  mapped to 404 in ApplyAction's error switch — invalid transitions (START/PAUSE/RESUME from DRAFT) and actions on a
  non-existent campaign return **500 INTERNAL_ERROR** instead of 409/404 (verified).
- **A10 (route inventory):** API-OTA-001/002/003 are registered in router.go OUTSIDE any auth middleware (public), but
  API_ROUTE_INVENTORY.md lists them as OPTIONAL_GATEWAY_SIGNATURE. Handlers self-check admin JWT for 002/003.

## Environment note

The acceptance DB is shared with a parallel probe run that concurrently creates/mutates ACC1-* fixtures (observed: a
vehicle binding flipped to REVOKED mid-run, extra vehicles/gateways/ECUs appeared). Every probe observation above was
recorded point-in-time against the live instance; the cards' `verified_by_probe` notes describe exactly what was seen.

## Verified status legend

✅ = success + failure paths exercised as documented · ⚠️ = verified but with gate/authorization-limited or anomalous
behavior · ❌ = route effectively broken on the acceptance schema (always errors).
