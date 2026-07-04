# V2X — Python Reference Model (REFERENCE ONLY)

> **STATUS: REFERENCE MODEL / GOLDEN-TEST SOURCE — NOT PRODUCTION RUNTIME.**
>
> Python V2X is a reference model and golden-test source only. Production V2X
> runtime is Go `cloud-v2x-worker` + C++ Gateway:
>
> - **Cloud**: Go `cloud-v2x-worker`
>   (`apps/cloud-workers-go/internal/v2x`) — authoritative reputation scoring,
>   BFT quorum, identity hard gate, Evidence generation.
> - **Vehicle**: C++ Gateway `V2XPolicyEngine`
>   (`apps/gateway-cpp/src/v2x_policy.cpp`) — real-time per-message safety.
> - **Reference**: this Python package — algorithm reference + pytest golden
>   cases (`packages/v2x/tests/`). NOT in `docker-compose.aegisdrive-final.yml`.
>
> Go golden-case tests
> (`apps/cloud-workers-go/internal/v2x/golden_test.go`) encode expected outputs
> derived from running this Python model; they do NOT call Python at runtime.
> This package must NOT be imported, called, or deployed as part of any
> production security path.

## Original Purpose

V2X trust policy and candidate pool — the algorithm reference that the Go
worker and C++ Gateway now authoritatively implement.
