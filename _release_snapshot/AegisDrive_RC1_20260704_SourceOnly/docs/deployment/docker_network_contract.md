# Docker Network Contract

**Document type:** Long-term deployment contract
**Status:** BINDING
**Scope:** AegisDrive final Docker stack (`docker-compose.aegisdrive-final.yml`), host-side local development, container-to-container networking, Console Web Vite proxy, compose profiles
**Companion documents:** `protocols/runtime_status_contract.md`, `protocols/gateway_profile_identity_contract.md`, `protocols/gateway_signed_request_contract.md` (these depend on the network topology being correct so that gateway ↔ cloud ↔ chain traffic can flow)

---

## 1. Purpose

This contract defines the network topology of the AegisDrive Docker stack. It exists
because the platform has historically been bitten by two related bug classes:

1. **The `127.0.0.1`-inside-a-container bug.** A container that points its upstream
   URL at `127.0.0.1:<port>` is in fact pointing at itself, not at the host or at
   another container. This produces `ECONNREFUSED 127.0.0.1:<port>` in container logs
   and silent failures in the request path.
2. **The proxy-target bug.** The Console Web Vite dev server proxies `/api/*` to a
   configurable target (`PROXY_API_TARGET`). In dev-on-host mode the target is
   `http://127.0.0.1:8000`; in Docker mode the target MUST be
   `http://cloud-api:8000`. Mixing the two produces a console that loads but cannot
   reach the API.

This contract is the single source of truth for which hostname and port to use in
each context. Any deviation is a deployment contract violation.

---

## 2. Two Networking Contexts

There are two distinct networking contexts. The URLs that are correct in one are
**wrong** in the other. Confusing them is the root cause of both bug classes above.

### 2.1 Host development context

Used when a developer runs one or more AegisDrive components **directly on the host**
(outside Docker), e.g. running `go run` for the Cloud API, `pnpm dev` for Console
Web, or running the C++ Gateway as a native process. In this context, each component
listens on `127.0.0.1` and is reached at `127.0.0.1:<port>`.

### 2.2 Docker container context

Used when components run **inside the `aegisdrive-net` Docker network** (the final
stack). In this context, each component is reached by its **service name** (e.g.
`cloud-api`, `gateway-cpp`, `besu`, `mysql`, `redis`, `minio`). The service name
resolves to the container's IP on the `aegisdrive-net` bridge network.

`127.0.0.1` inside a container refers to **the container itself**, not to the host
and not to any sibling container. Any container that uses `127.0.0.1` to reach a
sibling container is broken by construction.

---

## 3. Host Development URLs

These are the URLs to use when running components on the host, outside Docker. They
are also the URLs a developer types into a browser or uses with `curl` against a
locally-running stack.

| Component         | URL / address                | Notes                                                       |
|-------------------|------------------------------|-------------------------------------------------------------|
| Cloud API         | `http://127.0.0.1:8000`      | Go API server.                                              |
| Console Web       | `http://127.0.0.1:5173`      | Vite dev server.                                            |
| Gateway C++       | `http://127.0.0.1:8200`      | Native gateway process.                                     |
| Vehicle Ingress   | `http://127.0.0.1:8010`      | Vehicle ingress service.                                    |
| Besu RPC          | `http://127.0.0.1:8545`      | Besu JSON-RPC.                                              |
| MySQL             | `127.0.0.1:3307`             | Note: port 3307 on host, not 3306 (avoid clashing with host MySQL). |
| Redis             | `127.0.0.1:6379`             | Standard Redis port.                                        |
| MinIO (API)       | `http://127.0.0.1:9000`      | S3-compatible API.                                          |
| MinIO (console)   | `http://127.0.0.1:9001`      | MinIO web console.                                          |

**Important.** These URLs are valid **only** on the host. They MUST NOT appear in any
container's environment variables, configuration files, or runtime code paths when
the container is part of the Docker stack. Section 4 defines the container-side
equivalents.

---

## 4. Docker Service URLs

These are the URLs to use **inside the Docker network**, i.e. when one container
needs to reach another. They use the compose service name as the hostname.

| Component            | URL / address                | Notes                                                            |
|----------------------|------------------------------|------------------------------------------------------------------|
| Cloud API            | `http://cloud-api:8000`      | Reached by console-web, gateway-cpp, workers.                    |
| Console Web          | `http://console-web:5173`    | May also be reachable as `http://aegisdrive-console-web:5173` if the compose project name is prefixed; both forms SHOULD resolve. |
| Gateway C++          | `http://gateway-cpp:8200`    | Reached by vehicle-ingress (signed envelopes) and by cloud-api for callbacks. |
| Vehicle Ingress      | `http://vehicle-ingress:8010`| Reached by gateway-cpp and vehicle-simulator.                    |
| Vehicle Simulator    | `http://vehicle-simulator:8400` | Demo/testbench profile only.                                  |
| Besu RPC             | `http://besu:8545`           | Reached by cloud-api and workers (anchoring, receipt polling).   |
| MySQL                | `mysql:3306`                 | Standard MySQL port inside the network.                          |
| Redis                | `redis:6379`                 | Standard Redis port inside the network.                          |
| MinIO                | `http://minio:9000`          | S3-compatible API.                                               |

**Hard rule.** Inside the Docker network, no container configuration value, no
environment variable, no code path may use `127.0.0.1` (or `localhost`) to refer to
a sibling container. `127.0.0.1` inside a container refers to the container itself.
Any container that attempts to reach a sibling at `127.0.0.1:<port>` will get
`ECONNREFUSED 127.0.0.1:<port>` and the request will fail.

---

## 5. Console Web Vite Proxy Rule

The Console Web is a Vite dev server. It proxies `/api/*` requests to the Cloud API
so that the browser can call the API through the same origin. The proxy target is
configurable via the `PROXY_API_TARGET` environment variable.

### 5.1 Configuration file

The proxy is defined in:

```
apps/console-web/vite.config.ts
```

The proxy target reads `process.env.PROXY_API_TARGET`, with a default of
`http://127.0.0.1:8000`. The default is correct for host development; it is
**wrong** for the Docker stack.

### 5.2 Docker override

In `docker-compose.aegisdrive-final.yml`, the `console-web` service MUST set:

```yaml
environment:
  PROXY_API_TARGET: "http://cloud-api:8000"
```

This is the single load-bearing override. Without it, the Vite proxy inside the
`console-web` container would target `http://127.0.0.1:8000`, which inside the
container refers to the container itself — and since no API server runs inside the
console-web container, every proxied request would fail with `ECONNREFUSED
127.0.0.1:8000`.

### 5.3 Verification

The canonical verification command is:

```
docker logs aegisdrive-console-web
```

The logs MUST NOT contain any line of the form:

```
ECONNREFUSED 127.0.0.1:8000
```

If such a line appears, the proxy target override is missing or wrong, and the
console-web container is broken. The fix is to set
`PROXY_API_TARGET=http://cloud-api:8000` on the `console-web` service and recreate
the container.

---

## 6. Network Path Table

The following table enumerates every directed service-to-service call in the final
stack. A call not listed here SHOULD NOT exist; if a new call is introduced, this
table MUST be updated.

| Caller              | Callee         | Purpose                                                        | URL used by caller              |
|---------------------|----------------|----------------------------------------------------------------|---------------------------------|
| Console Web         | Cloud API      | Vite proxy of `/api/*` from the browser.                       | `http://cloud-api:8000`         |
| Cloud API           | MySQL          | All persistent reads/writes.                                   | `mysql:3306`                    |
| Cloud API           | Redis          | Nonce store, rate limit, cache.                                | `redis:6379`                    |
| Cloud API           | MinIO          | OTA artifact storage, evidence batch blobs.                    | `http://minio:9000`             |
| Cloud API           | Besu           | Submit anchoring txs, poll receipts, read on-chain state.      | `http://besu:8545`              |
| Gateway C++         | Cloud API      | Manifest fetch, key-grant, chunk fetch, evidence events, audit, heartbeat (all signed per `gateway_signed_request_contract.md`). | `http://cloud-api:8000`         |
| Gateway C++         | Vehicle Ingress | Signed envelopes forwarded to the vehicle ingress stream.     | `http://vehicle-ingress:8010`   |
| Vehicle Ingress     | Redis          | Redis streams for inbound vehicle envelopes.                   | `redis:6379`                    |
| Vehicle Ingress     | MySQL          | Persistent state for ingress.                                  | `mysql:3306`                    |
| Workers             | MySQL          | Job state, batch records, binding records.                     | `mysql:3306`                    |
| Workers             | Redis          | Job queue, lease coordination.                                 | `redis:6379`                    |
| Workers             | Besu           | Anchoring submission, receipt polling.                         | `http://besu:8545`              |
| Vehicle Simulator   | Vehicle Ingress | Simulated vehicle traffic (demo/testbench profile only).      | `http://vehicle-ingress:8010`   |
| Vehicle Simulator   | Gateway C++    | Simulated gateway-bound traffic (demo/testbench profile only). | `http://gateway-cpp:8200`       |

**Notes.**

- The Cloud API is the single ingress for all gateway-signed requests. The Gateway
  does not call MySQL, Redis, or Besu directly in the final stack; all such access is
  mediated by the Cloud API. (This is a deliberate architectural choice: it keeps the
  blockchain credentials and the DB credentials off the vehicle-resident gateway.)
- The Vehicle Simulator is part of the `demo` and `testbench` profiles, not the
  default profile. See Section 8.
- The Command Worker is part of the `planned-command` profile, not the default
  profile. See Section 8.

---

## 7. Docker Network

### 7.1 Network name

The Docker network used by the final stack is:

```
aegisdrive-net
```

It is defined in `docker-compose.aegisdrive-final.yml` as an external-or-internal
bridge network. All services in the final stack MUST be attached to `aegisdrive-net`.
A service not on this network cannot resolve sibling service names and will fail
with `EAI_AGAIN` / DNS resolution errors.

### 7.2 Network driver

The network uses the default `bridge` driver. No overlay, no host, no macvlan. The
final stack is single-host.

### 7.3 Service naming

Compose service names are the DNS names used inside `aegisdrive-net`. The service
names in the final stack are:

- `cloud-api`
- `console-web`
- `gateway-cpp`
- `vehicle-ingress`
- `vehicle-simulator` (demo/testbench profile)
- `besu`
- `mysql`
- `redis`
- `minio`
- `command-worker` (planned-command profile — see Section 8.2)

If the compose project name is prefixed (e.g. `aegisdrive-console-web`), the bare
service name (`console-web`) still resolves on `aegisdrive-net` because compose
creates network aliases for both the bare name and the project-prefixed name.

---

## 8. Compose Profile Rules

Compose profiles control which services start. The final stack defines three
profiles beyond the default.

### 8.1 Default profile

The default profile (no `--profile` flag, no `COMPOSE_PROFILES` env var) starts all
**final** services:

- `cloud-api`
- `console-web`
- `gateway-cpp`
- `vehicle-ingress`
- `besu`
- `mysql`
- `redis`
- `minio`

This is the production-shaped stack. It does NOT include the vehicle simulator and
does NOT include the command worker.

### 8.2 `demo` / `testbench` profiles

The `demo` and `testbench` profiles additionally start:

- `vehicle-simulator`

These profiles are used for end-to-end demos and for load testbenches. They are not
used in production. Starting either profile implies the default profile's services
are also started (compose starts a service if its profile is active OR if it has no
profile).

### 8.3 `planned-command` profile

The `planned-command` profile additionally starts:

- `command-worker`

The command worker is **PLANNED**, not shipped. It corresponds to audit items
**AUD-09 / AUD-10 / AUD-11**, which call out that the command-path worker is
specified and reserved but is not yet implemented or wired into the default stack.
The `planned-command` profile exists so that:

- The compose file can carry the service definition for review and future wiring.
- The service can be started in isolation for development and audit verification.
- The default stack is not polluted by a not-yet-shipped component.

The `command-worker` service MUST NOT be in the default profile. A production-shaped
deployment MUST NOT run `command-worker` until AUD-09/10/11 are closed and the
service is promoted to the default profile by an explicit contract update.

### 8.4 Profile matrix

| Profile              | Services added beyond default | Status                  |
|----------------------|-------------------------------|-------------------------|
| (default, none)      | —                             | Production-shaped.      |
| `demo`               | `vehicle-simulator`           | Demo / testbench.       |
| `testbench`          | `vehicle-simulator`           | Load testbench.         |
| `planned-command`    | `command-worker`              | PLANNED (AUD-09/10/11). |

`demo` and `testbench` are interchangeable from a service-start perspective; they
exist as separate names so that operators can distinguish a demo run from a
benchmark run in logs and audit trails.

---

## 9. Verification Checklist

The following checks MUST pass on a deployed final stack. They are the operational
expression of this contract.

### 9.1 Console Web proxy target

```
docker logs aegisdrive-console-web
```

- MUST NOT contain `ECONNREFUSED 127.0.0.1:8000`.
- If a proxied `/api/*` request is made from the browser, the console-web container
  MUST forward it to `http://cloud-api:8000` and return a 2xx (or a sane 4xx/5xx
  from the API), not a proxy error.

### 9.2 Cloud API reachability from gateway-cpp

```
docker exec aegisdrive-gateway-cpp curl -sS http://cloud-api:8000/healthz
```

- MUST return a 2xx. A `Could not resolve host` or `Connection refused` indicates
  the gateway is misconfigured to use `127.0.0.1`.

### 9.3 Besu reachability from cloud-api

```
docker exec aegisdrive-cloud-api curl -sS -X POST http://besu:8545 \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"web3_clientVersion","params":[],"id":1}'
```

- MUST return a JSON-RPC response. A connection failure indicates the Cloud is
  misconfigured to use `127.0.0.1:8545`.

### 9.4 MySQL / Redis reachability from cloud-api

- Cloud API logs at startup MUST show successful connection to `mysql:3306` and
  `redis:6379`. A connection to `127.0.0.1:3307` or `127.0.0.1:6379` from inside
  the container is a contract violation.

### 9.5 Network membership

```
docker network inspect aegisdrive-net
```

- The listed containers MUST include every default-profile service. A service not
  attached to `aegisdrive-net` cannot be reached by its service name.

### 9.6 Profile isolation

- `docker compose -f docker-compose.aegisdrive-final.yml up` (no `--profile`) MUST
  NOT start `command-worker`. If `command-worker` starts, it has been incorrectly
  added to the default profile and the deployment is in violation of AUD-09/10/11's
  PLANNED status.

---

## 10. Release and Git Metadata Caveat

This section records a known operational caveat that affects deployment provenance
but does not affect the network contract itself.

- **Git metadata is BROKEN** in the current workspace snapshot. The commit history
  is not reliable for provenance attribution.
- **Release tag is BLOCKED** as a consequence. No version tag can be cut from the
  broken metadata without a clean history.
- **Only a clean snapshot is available** for deployment. The snapshot's contents are
  authoritative for the code, but its git provenance is not.

Implications for this contract:

- The Docker images built from the snapshot carry no reliable git SHA. Image tags
  MUST use an out-of-band version scheme (e.g. a build timestamp or a sequential
  build number) until the git metadata is repaired.
- The `aegisdrive-net` network topology, the service URLs, and the profile rules in
  this document are independent of git provenance and remain fully binding.
- Any audit log entry that records a "release version" MUST record the out-of-band
  build identifier, not a git SHA, until the metadata is repaired and a release tag
  is cut.

This caveat does not weaken any other section of this contract.

---

## 11. Cross-References

- `protocols/runtime_status_contract.md` — depends on Cloud ↔ Besu reachability
  (Section 6 of this document) for the `ANCHORING → PENDING_RECEIPT → ANCHORED`
  transitions.
- `protocols/gateway_profile_identity_contract.md` — depends on Cloud ↔ MySQL
  reachability for binding-record persistence and on Cloud ↔ Besu for on-chain
  verification.
- `protocols/gateway_signed_request_contract.md` — depends on Cloud ↔ Redis
  reachability for the nonce-replay store (Section 13 of that document).

---

## 12. Contract Versioning

This contract is versioned as a whole. Any change to:

- the host URLs in Section 3,
- the service URLs in Section 4,
- the Console Web proxy rule in Section 5,
- the network path table in Section 6,
- the network name in Section 7,
- the profile rules in Section 8,

requires a new major version of this document and a coordinated update to
`docker-compose.aegisdrive-final.yml`, `apps/console-web/vite.config.ts`, and any
service-level configuration that embeds a URL. Additive changes (e.g. a new
non-default profile) do not require a major version bump.

**Current version:** 1.0
**Effective date:** see git history of this file (with the caveat that git metadata
is currently broken per Section 10; treat the file's mtime as the effective date
until the metadata is repaired)
