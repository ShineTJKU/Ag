# V2X Ingress Adapter Boundary — 正式声明

> Canonical scope: docs/project-history/2026-08-09_trustbase_plan.md 第 7 步
> （"V2X ingress adapter boundary"）。角色: chain-dev。
> This document is the *formal boundary declaration* for how V2X decision
> input arrives at the AegisDrive cloud decision pipeline.

## 1. The seam

AegisDrive receives V2X decision input through ONE canonical seam:

```
vehicle.v2x.decision   (Redis Stream)
   └─ consumed by  v2x-worker (apps/cloud-workers-go/internal/v2x)
```

Everything upstream of that stream — how a *signed observation physically
arrives* — is an INGRESS concern. The upper security closed loop
(identity → payload-identity binding → reputation → candidate BFT →
evidence → settlement) runs entirely downstream of that stream and is
**unchanged by any ingress adapter**.

## 2. Declared status (formal statement)

| Transport            | Status in this boundary                | Implementation                              |
|----------------------|----------------------------------------|---------------------------------------------|
| HTTP (simulation)    | **supported simulation ingress**       | vehicle-ingress-go (HMAC + payload-identity) via `HttpV2XAdapter` |
| Replay (simulation)  | **supported simulation ingress**       | `ReplayVXAdapter` (normalized trace)        |
| PC5 / 802.11p        | **external adapter boundary**          | `FuturePC5Adapter` (fail-closed stub)       |

- HTTP and Replay are *supported simulation* ingress for dev / demo / research.
- PC5 / 802.11p is declared **external**: this process does not (and refuses
  to) simulate radio PHY/MAC or the IEEE 1609.2 certificate exchange. A real
  PC5 adapter is an external component that must perform its own PHY/MAC
  capture and 1609.2 verification, then land on the SAME
  `vehicle.v2x.decision` seam via `V2XIngressPort`.

## 3. Normalized Replay trace schema

The Replay adapter consumes a JSON array of entries with six canonical
fields plus transport identity (plan step 7):

```
timestamp   int64    # unix seconds
sender_id   string   # V2X broadcaster identity
message_type string  # BSM / SPaT / CAM / DENM / ...
payload     string   # opaque observation body
signature   string   # recorded signature (carried verbatim, never fabricated)
position    string   # optional geo-position
vehicle_id  string   # envelope transport binding
gateway_id  string   # envelope transport binding
```

## 4. Security / correctness invariants (fail-closed)

1. **Identity binding (P0-1)**: `sender_id == vehicle_id`. The production
   worker rejects payload `source_id != envelope.vehicle_id`; the trace schema
   enforces equality so every replayed entry is consumable by the unchanged
   worker. Reporting observations *about* others is the candidate/support BFT
   model and stays out of this ingress.
2. **Signature never fabricated**: a replayed or HTTP-normalized entry always
   carries the *recorded* signature. `SigVerified` is set true ONLY by the
   HTTP adapter after vehicle-ingress verification; the Replay adapter always
   leaves it false. The worker's downstream signature/replay gate is the
   authority.
3. **Canonical wire shape**: every adapter emits the exact `bus.Message`
   shape vehicle-ingress publishes for `V2X_DECISION`. Proven by
   `TestWorkerParseEquivalence` (unit) and `TestIngressReplayRealRedis`
   (real Redis round-trip).
4. **No fake PHY/MAC**: `FuturePC5Adapter.Ingest` always returns
   `ErrNotSupported`. Nothing is emitted; no decision is made on an
   unauthenticated radio claim.

## 5. Independent verification

- gofmt / go vet: clean (default + `integration` tags).
- Unit: `go test -count=1 ./internal/v2x/ingress/` → PASS.
- Upper-loop non-regression: `go test -count=1 ./internal/v2x/...` and
  `go test -count=1 ./...` (module) → 0 FAIL.
- Real Redis (integration tag, throwaway stream, production stream untouched):
  `AEGIS_TEST_REDIS_URL=redis://127.0.0.1:6379/0 go test -tags=integration \
   -run TestIngressReplayRealRedis ./internal/v2x/ingress/` → PASS.
