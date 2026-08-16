# Console V2 Backend Binding Policy

## Binding Rule

Console V2 consumes the existing accepted backend runtime and API contract. It
does not redefine or extend them. A page reads a typed view model produced by a
V2 API client and truth adapter; page code does not scatter `fetch()` calls or
infer backend DTOs.

## Adapter Responsibilities

The V2 client layer will own:

- request construction and authentication headers;
- typed response parsing;
- 401/403/error normalization;
- availability and freshness handling;
- authority/source metadata;
- correlation identifiers and evidence references when provided;
- explicit simulation markers.

The view-model layer will own display-ready composition only. It must not turn
missing values into healthy values, pending operations into settled operations,
or a transport success into a business success.

## Required State Dimensions

Every feature that has backend state must keep these dimensions separate where
the contract provides them:

- availability: `AVAILABLE`, `UNAVAILABLE`, `UNKNOWN`;
- freshness: `CURRENT`, `STALE`, `UNKNOWN`;
- authority: `AUTHORITATIVE`, `DERIVED`, `AGGREGATED`, `CONFIGURED`, `UNKNOWN`;
- data origin: live telemetry, chain-derived, backend-derived, simulated,
  demo-config, or unknown;
- business state: the backend canonical enum, not a page-specific replacement.

## Page Bindings

| Page | Adapter scope | Forbidden inference |
|---|---|---|
| Overview | system health, fleet/gateway, security, evidence, operations, chain summaries | sample KPI values or global health score |
| Vehicles | vehicle identity, registration, binding, availability, gateway, operations | registration as binding or binding as availability |
| Tasks | operation/task state, targets, authorization, evidence, settlement | pending as completed |
| Monitoring | services, latency, heartbeats, throughput, dependencies, runtime logs | incident response or analyst case state |
| Security | incidents, investigations, affected assets, response, evidence | threat/risk/confidence score unless authoritative |
| Evidence | record, batch, Merkle, anchor, settlement, verification | `tx_hash` as anchored |
| Chain | chain instance, node/peer, contracts, blocks, transactions, anchors | canonical contract selection from list order |

## Failure and Empty States

401/403 remain authorization failures. 404/empty remains empty or unavailable
according to the contract. 5xx and `NOT_IMPLEMENTED` remain degraded/backend
required states. No adapter may provide a mock fallback that looks like a
successful production response.

## Simulation

Until the backend changes through a separate authorized change, OTA execution
and V2X location are labelled `SIMULATED`. This label is part of the data
origin, not a decorative badge that a page may omit.

## Contract Change Rule

If implementation needs a backend field or endpoint that is not in the
authoritative contract, V2 renders an explicit unknown/unavailable state and
opens a separate backend CR. V2 must not modify backend code or contract
artifacts as a UI workaround.

