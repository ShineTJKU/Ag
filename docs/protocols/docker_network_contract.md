# Docker Network Configuration Contract

> **Status:** Normative. All Docker Compose services and Console Web containers MUST
> conform to this contract. Last updated: 2026-08-02.

## 1. Purpose

This document defines the network addressing contract for AegisDrive services running
under Docker Compose. It specifies host-development URLs, Docker service URLs, service
names, port mappings, and the rules that Console Web and other containers MUST follow
when addressing peer services.

## 2. Service Registry

| Service              | Docker Compose service name   | Container port | Host port | Protocol |
|----------------------|-------------------------------|----------------|-----------|----------|
| Cloud API (Go)       | `aegisdrive-cloud-api`        | 8000           | 8000      | HTTP     |
| Cloud Workers (Go)   | `aegisdrive-cloud-workers`    | —              | —         | internal |
| Console Web          | `aegisdrive-console-web`      | 80             | 5173/80   | HTTP     |
| Besu RPC             | `besu-rpc`                    | 8545           | 8545      | JSON-RPC |
| MySQL                | `aegisdrive-mysql`            | 3306           | 3306      | MySQL    |
| Redis                | `aegisdrive-redis`            | 6379           | 6379      | Redis    |
| MinIO                | `aegisdrive-minio`            | 9000           | 9000      | HTTP/S3  |
| Signal Hub           | `aegisdrive-signal-hub`       | 8082           | 8082      | HTTP     |
| Vehicle Digital Twin | `aegisdrive-vehicle-twin`     | 8081           | 8081      | HTTP     |
| Gateway (C++)        | `aegisdrive-gateway-cpp`      | 8080           | 8080      | HTTP     |

## 3. Addressing Rules

### 3.1 Inter-container communication (Docker Compose)

Containers MUST address peer services by Docker Compose service name, NOT by
`127.0.0.1` or `localhost`. The Docker Compose internal DNS resolves service names
to container IPs.

**Correct:**
```
http://aegisdrive-cloud-api:8000/api/v1/...
http://besu-rpc:8545
http://aegisdrive-mysql:3306
```

**Forbidden:**
```
http://127.0.0.1:8000/api/v1/...   # Will fail: no service on localhost inside container
http://localhost:8545              # Will fail: Besu is in another container
```

### 3.2 Host development (local dev outside Docker)

When running services directly on the host (e.g., `go run` or `npm run dev` outside
Docker), services are addressed at `127.0.0.1`:

```
http://127.0.0.1:8000    # Cloud API
http://127.0.0.1:8545    # Besu RPC
http://127.0.0.1:3306    # MySQL
http://127.0.0.1:6379    # Redis
http://127.0.0.1:9000    # MinIO
```

### 3.3 Console Web Vite proxy configuration

Console Web uses Vite's dev-server proxy to forward API requests to the Cloud API.
The proxy target is configured via environment variables:

| Environment variable          | Purpose                          | Local default                | Docker default                          |
|-------------------------------|----------------------------------|-------------------------------|-----------------------------------------|
| `VITE_API_PROXY_TARGET`       | Cloud API proxy target           | `http://127.0.0.1:8000`       | `http://aegisdrive-cloud-api:8000`      |
| `CONSOLE_API_TARGET`          | Runtime API base (production)    | `http://127.0.0.1:8000`       | `http://aegisdrive-cloud-api:8000`      |

**Rule:** `VITE_API_PROXY_TARGET` takes priority; if absent, the code falls back to
`PROXY_API_TARGET` (legacy name), then to `http://127.0.0.1:8000`.

In production Docker builds, the Console Web container serves static files via nginx
and proxies `/api` to `aegisdrive-cloud-api:8000`. The nginx config MUST contain:

```nginx
location /api/ {
    proxy_pass http://aegisdrive-cloud-api:8000;
}
location / {
    try_files $uri $uri/ /index.html;
}
```

## 4. Environment Variable Files

### 4.1 `.env.development` (local host development)

```
VITE_API_PROXY_TARGET=http://127.0.0.1:8000
```

### 4.2 `.env.production` (Docker / server)

```
VITE_API_PROXY_TARGET=http://aegisdrive-cloud-api:8000
CONSOLE_API_TARGET=http://aegisdrive-cloud-api:8000
```

## 5. Health Check Endpoints

Each service SHOULD expose a health endpoint for Docker Compose health checks:

| Service         | Path                  | Expected response        |
|-----------------|-----------------------|--------------------------|
| Cloud API       | `GET /healthz`        | `200 {"status":"ok"}`    |
| Console Web     | `GET /`               | `200` (nginx serves SPA) |
| Besu RPC        | `POST /` (eth_blockNumber) | `200` JSON result   |
| MySQL           | `mysqladmin ping`     | `mysqld is alive`        |
| Redis           | `redis-cli ping`      | `PONG`                   |
| MinIO           | `GET /minio/health/live` | `200`                 |

## 6. Violations and Enforcement

- **Violation:** Console Web container using `127.0.0.1` to reach Cloud API.
  **Impact:** Connection refused; all API calls fail.
  **Fix:** Use `aegisdrive-cloud-api:8000` in the nginx proxy and Vite config.

- **Violation:** Vite config hardcoding `http://127.0.0.1:8000` without reading
  `VITE_API_PROXY_TARGET`.
  **Impact:** Docker deployment cannot redirect API traffic to the correct service.
  **Fix:** Read environment variable with fallback chain (see §3.3).

- **Violation:** `chain-init` container running `npx hardhat compile` at runtime.
  **Impact:** Requires internet access; slow startup; non-deterministic.
  **Fix:** Precompile Solidity artifacts during Docker build phase only
  (see `infra/docker/Dockerfile.chain-init`).
