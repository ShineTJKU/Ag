# Stage 1: Build
FROM golang:1.24-alpine AS builder
WORKDIR /app
# local replace targets ../../packages/* (go.mod replace aegisdrive/canonical
# and aegisdrive/authorityprotocol => ../../packages/*). Docker build context
# must include apps/packages at the same relative location or `go mod download`
# fails with "no such file". Build with:
#   docker build -f apps/cloud-api-go/Dockerfile --build-context packages=packages apps/cloud-api-go
# (the --build-context mounts packages/ at /app/../../packages inside the build).
COPY go.mod go.sum ./
COPY --from=packages . ../../packages/
RUN go mod download
COPY . .

# Build identity injected at link time (RUNTIME-CONFIG-01 §7/§44).
ARG GIT_COMMIT=unknown
ARG VERSION=dev
ARG BUILD_TIME=unknown
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-api-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-api-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-api-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o cloud-api ./cmd/cloud-api
# migration-runner job binary (RUNTIME-CONFIG-01 §23-26): the ONLY schema
# writer; application containers run verify-only.
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-api-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-api-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-api-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o migrate ./cmd/migrate

# Stage 2: Runtime
FROM alpine:3.21
ARG GIT_COMMIT=unknown
ARG VERSION=dev
ARG BUILD_TIME=unknown
LABEL org.opencontainers.image.title="AegisDrive Go Cloud API" \
      org.opencontainers.image.description="AegisDrive blockchain-anchored vehicle security cloud service" \
      org.opencontainers.image.vendor="AegisDrive" \
      org.opencontainers.image.revision="${GIT_COMMIT}" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.created="${BUILD_TIME}"
RUN apk add --no-cache ca-certificates tzdata curl sed
WORKDIR /app
COPY --from=builder /app/cloud-api .
COPY --from=builder /app/migrate .
# Runtime V1 entrypoint: materializes DATABASE_URL from the mounted MySQL
# password secret (RUNTIME-CONFIG-01 §6/§27).
COPY runtime/entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh
# Non-root runtime user (image identity audit finding).
RUN adduser -D -u 10001 aegis && chown -R aegis:aegis /app
USER aegis
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=10s --retries=3 --start-period=15s \
  CMD curl -f http://127.0.0.1:8000/health || exit 1
ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["./cloud-api"]
