# Stage 1: build
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -o vehicle-ingress ./cmd/vehicle-ingress

# Stage 2: runtime
FROM alpine:3.21
LABEL org.opencontainers.image.title="AegisDrive Vehicle Ingress" \
      org.opencontainers.image.description="Vehicle-side ingress plane for signed AegisDrive gateway envelopes" \
      org.opencontainers.image.vendor="AegisDrive"
RUN apk add --no-cache ca-certificates tzdata curl
WORKDIR /app
COPY --from=builder /app/vehicle-ingress .
EXPOSE 8010
HEALTHCHECK --interval=15s --timeout=5s --retries=5 --start-period=10s \
  CMD curl -f http://127.0.0.1:8010/health || exit 1
ENTRYPOINT ["./vehicle-ingress"]
