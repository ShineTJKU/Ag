# OTA End-to-End Interaction Report

## Scope

This report summarizes the production OTA interaction chain that Console Web, Cloud API, Gateway, Simulator, Evidence, and Besu must preserve.

## Real Closed Loop

The current closed loop is:

`Cloud upload -> publish -> campaign batch authorization -> Gateway profile -> manifest/chunk download -> key-grant -> AES-GCM decrypt -> plaintext hash verify -> simulator install -> evidence record -> Besu anchor`

## Key Delivery Model

The current target model is a three-layer key flow:

1. Cloud generates `release_data_key` as the content encryption key.
2. Cloud stores `release_data_key` wrapped by `OTAKeyWrapSecret`.
3. Cloud unwraps that release key during key-grant and re-wraps it for the requesting Gateway public key.

Gateway then unwraps the returned key with its local private key and decrypts the OTA payload.

## Interaction Contract Principles

All modules must align on:

1. Unified identifiers such as `release_id`, `campaign_id`, `gateway_id`, `vehicle_id`, `grant_id`, `key_grant_id`, `evidence_id`.
2. Unified response envelopes including `ok`, `data`, `request_id`, and canonical status fields.
3. Unified evidence / anchor semantics.
4. Unified display semantics so UI renders only protocol truth, not frontend inference.

## Product UI Implication

Formal pages must show only real business operations and real audit state:

1. Release operations.
2. Campaign operations.
3. Key grant state.
4. Chunk / hash / decrypt state.
5. Install result.
6. Evidence record state.
7. Anchor receipt state.

Planning notes, acceptance summaries, and architecture explanations must live in docs or hidden dev routes.
