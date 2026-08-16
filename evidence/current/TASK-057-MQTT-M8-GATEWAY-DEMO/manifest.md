# TASK-057 MQTT M8 Deployable Vehicle-Cloud Connectivity Runtime — Acceptance Evidence

Date: 2026-08-16
Base commit: 5a86ede5 (M8 aegis side implementation)
Branch: task-050-mqtt-m8-gateway-demo
Acceptance script: scripts/verification/mqtt/m8_gateway_demo.ps1
Result: PASS (24/24 checks) — M8_CONNECTIVITY_RUNTIME_ACCEPTANCE_PASS

## Environment
- OS: Windows, pwsh 7
- Docker: mysql:8.4 (127.0.0.1:33308), eclipse-mosquitto:2.0 (TLS 127.0.0.1:18883)
- Go 1.24, paho.mqtt.golang v1.4.3, proxy 127.0.0.1:7890
- mTLS PKI: deploy/runtime-v1/secrets/mqtt (test-enhanced temp ACL, never a
  deploy/runtime-v1 change)

## Full closed loop (user M8 ruling: Web Console → HTTPS → Cloud → Outbox →
mqtt-publisher → Broker → Gateway-v3 → OVB → result → mqtt-ingress → Inbox →
Cloud)
1. POST /commands (m8-demo-api) → cloud_commands PENDING + message_outbox
   row (SignedEnvelopeV1 by operator key)
2. mqtt-publisher drains outbox → MQTT QoS1 PUBACK → cloud_commands DELIVERED
   (new transition, message_id == command_id)
3. gateway-v3 (MQTT channel) verifies envelope (demo) → decision chain
   ALLOW (ALL_GATES_PASS) → simulator executor EXECUTED
4. gateway publishes RESULT as a gateway-SIGNED SignedEnvelopeV1
   (vehicle→cloud; new signing path) → mqtt-ingress
5. mqtt-ingress: inbox dedup → VerifySignature (demo engine, AEGIS_SIGNER_KEY)
   → FastPathAuthorize → command.result AUTHORIZED → cloud_commands ACKED
   (ack_received=1, acked_at, ack_data)
6. OTA: POST /ota/campaigns → outbox ota/notify → gateway → ota/progress +
   ota/result (signed) → ingress → ota_campaigns COMPLETED (completed_count=1)
7. Web console: GET / 200 + POST /api/decide → ALLOW

## Checks (acceptance_run.log)
1-6 build/vet/test (workers + gateway) PASS
7 mysql-running 8 mysql-accepting 9 broker-running
10 demo-api-running 11 publisher-running 12 ingress-running 13 gateway-running
14 command-created (QUEUED) 15 gateway-decided (ALLOW)
16 gateway-reported-result 17 ingress-ingested (AUTHORIZED)
18 command-acked-db (cloud_commands status=ACKED) 19 inbox-has-result (=1)
20 ota-created 21 gateway-ota-notify 22 gateway-ota-result
23 ota-completed-db (COMPLETED:1) 24 console-up + console-decide (ALLOW)

## DB snapshots (evidence)
cloud_commands:    CMD-… status=ACKED ack_received=1 acked_at=… ack_data={…}
message_inbox:     3 rows PROCESSED/AUTHORIZED (command.result, ota.progress,
                   ota.result) with payload digests
ota_campaigns:     CAMP-… status=COMPLETED completed_count=1
message_outbox:    2 rows PUBLISHED (command.request + ota.install.notify)

## Implementation notes (this acceptance run)
- gateway-v3 mqttc: new vehicle→cloud envelope SIGNING path (Ed25519 over the
  frozen ADR-015 canonical hash; issuer AID = signer pubkey hex; DemoKELSeq/
  DemoControlEpoch override). Commands/result + ota/progress + ota/result are
  now signed envelopes instead of bare JSON.
- mqtt-ingress: AEGIS_SIGNER_KEY (hex seed file) accepted beside
  AEGIS_SIGNER_PUB for the demo authority engine.
- mqtt-publisher: after broker PUBACK of a commands/request, cloud_commands
  advances PENDING→DELIVERED (message_id == command_id convention) so the
  result ingestor can ACK.
- cloud_commands DDL: added ack_received column (missing from the demo-api
  EnsureSchema; worker/result ingestors already used it).

## Files
- acceptance_run.log
- cloud_commands_snapshot.txt / message_inbox_snapshot.txt /
  ota_campaigns_snapshot.txt / message_outbox_snapshot.txt
- manifest.md (this file)
- manifest.sha256
