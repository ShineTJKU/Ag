# Digital Key — Python Reference Package (DEPRECATED)

> **STATUS: DEPRECATED / REFERENCE ONLY — NOT PRODUCTION RUNTIME.**
>
> This package is a deprecated/reference-only Python prototype. It is not used
> by the production Digital Key runtime. The production runtime is implemented
> by:
>
> - **Cloud**: Go `cloud-digital-key-worker`
>   (`apps/cloud-workers-go/internal/digitalkey`)
> - **Vehicle**: C++ Gateway digital key policy
>   (`apps/gateway-cpp/src/`)
>
> This package is retained only as an algorithm reference. It must NOT be
> imported, called, or deployed as part of any production security path.
> Golden-case JSON fixtures may be extracted from it for cross-language
> alignment tests; after that the package can be moved to `archive/legacy-python/`.

## Original Purpose

DigitalKey verification helpers (signature verification, nonce store, access
policy, unlock request, digital key evidence, digital key model) — the
algorithm prototype that the Go worker and C++ Gateway now authoritatively
implement.
