# Stage 1: Build
FROM golang:1.24-alpine AS builder
WORKDIR /app
# local replace targets ../../packages/* (go.mod replace aegisdrive/canonical
# and aegisdrive/authorityprotocol => ../../packages/*). Docker build context
# must include apps/packages at the same relative location or `go mod download`
# fails with "no such file". Build with:
#   docker build -f apps/cloud-api-go/Dockerfile --build-context packages=apps/packages apps/cloud-api-go
# (the --build-context mounts apps/packages at /app/../../packages inside the build).
COPY go.mod go.sum ./
COPY --from=packages . ../../packages/
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o cloud-api ./cmd/cloud-api

# Stage 2: Runtime
FROM alpine:3.21
LABEL org.opencontainers.image.title="AegisDrive Go Cloud API" \
      org.opencontainers.image.description="AegisDrive blockchain-anchored vehicle security cloud service" \
      org.opencontainers.image.vendor="AegisDrive"
RUN apk add --no-cache ca-certificates tzdata curl
WORKDIR /app
COPY --from=builder /app/cloud-api .
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=10s --retries=3 --start-period=15s \
  CMD curl -f http://127.0.0.1:8000/health || exit 1
ENTRYPOINT ["./cloud-api"]
