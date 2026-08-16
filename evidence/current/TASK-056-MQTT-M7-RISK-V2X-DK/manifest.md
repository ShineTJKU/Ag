# TASK-056 MQTT M7 Risk / V2X / DigitalKey — Acceptance Evidence

Date: 2026-08-16
Base commit: 0c05e2bf (M6 implementation)
Branch: task-050-mqtt-m7-risk-v2x-dk
Acceptance script: scripts/verification/mqtt/m7_risk_v2x_dk.ps1
Result: PASS (11/11 checks)

## Environment
- OS: Windows, pwsh 7.6.4
- Docker 29.5.3: mysql:8.4 (33308), eclipse-mosquitto:2.0 (TLS 8883)
- Go 1.24, paho.mqtt.golang v1.4.3
- Network via system proxy 127.0.0.1:7890

## Implementation
- internal/digitalkey/mqtt_revoke.go: RevokeService (HTTP revoke → 
  digital_key_authorizations REVOKED + signed revocation envelopes to
  credentials/revoke AND digital-key/notify via outbox) + RevokeHTTP adapter.
- internal/messaging/events: Ingestor (risk_events / security_events /
  v2x_evidence_metadata; Inbox dedup + envelope verify + FastPathAuthorize
  HISTORICAL). Large V2X blobs go over HTTPS (payload_ref) — MQTT metadata only.

## Checks (acceptance_run.log)
1. go-build=PASS  2. go-vet=PASS  3. go-test-unit=PASS (incl. dk/v2x regression)
4. mysql-running=PASS  5. mysql-accepting=PASS  6. broker-running=PASS
7. revoke-and-events-loop=PASS  8. vehicle-received-revoke=PASS
9. risk-event=PASS  10. security-event=PASS  11. v2x-evidence=PASS
+ forged-denied=PASS (sub-check)

## Real-environment tests
- TestM7RevokeDeliveredToVehicle PASS — HTTP revoke → authorizations REVOKED,
  outbox rows for both topics, cloud publishes, vehicle receives:
    VEHICLE_RECEIVED_REVOKE {"version":"1","message_id":"REV-1786885...
- TestM7EventIngest PASS — risk (EVT-001 spoofing HIGH) + security (EVT-002
  intrusion) persisted; v2x evidence metadata (EVD-001) with HTTPS blob +
  SHA-256 digest verified; duplicate message_id deduped; forged event (wrong
  key) → DENY_KERI_INVALID, not persisted.

## DB snapshots (evidence)
risk_events:      VEH-001 | EVT-001 | spoofing | HIGH
security_events:  VEH-001 | EVT-002 | intrusion
v2x_evidence_metadata: VEH-001 | EVD-001

## Design notes
1. Revocation and events now flow over the unified messaging platform
   (outbox/inbox/envelope/authority from M1..M6). Existing digitalkey/v2x/soc
   workers UNTOUCHED (parallel channel, regression green).
2. V2X evidence: MQTT carries metadata (payload_ref + payload_digest); the
   blob itself downloads over HTTPS and the digest is verified — control/data
   plane separation per ADR-016.
3. Test-enhanced ACL (temp file) grants cloud-operator revoke publish + vehicle
   events publish rights — not a deploy/runtime-v1 change.

## Files
- acceptance_run.log
- risk_snapshot.txt / security_snapshot.txt / v2x_snapshot.txt
- manifest.md (this file)
- manifest.sha256
