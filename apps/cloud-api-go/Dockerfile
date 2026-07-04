# Stage 1: Build
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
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
