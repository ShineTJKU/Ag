FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
COPY vendor ./vendor
COPY . .

# Build identity (RUNTIME-CONFIG-01 §7): every worker binary carries the git
# commit it was built from; no worker image is ever just :latest.
ARG GIT_COMMIT=unknown
ARG VERSION=dev
ARG BUILD_TIME=unknown
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/ota-worker ./cmd/ota-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/evidence-worker ./cmd/evidence-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/anchor-worker ./cmd/anchor-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/evidence-ingest-worker ./cmd/evidence-ingest-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/v2x-worker ./cmd/v2x-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/digital-key-worker ./cmd/digital-key-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/telemetry-worker ./cmd/telemetry-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/command-worker ./cmd/command-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/settlement-feedback-worker ./cmd/settlement-feedback-worker
# projection-worker (RM2-11) was missing from the image while the canonical
# compose ran it — fixed: it is now built and shipped like every other worker.
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false \
      -ldflags "-X aegisdrive/cloud-workers-go/internal/buildinfo.GitCommit=${GIT_COMMIT} -X aegisdrive/cloud-workers-go/internal/buildinfo.Version=${VERSION} -X aegisdrive/cloud-workers-go/internal/buildinfo.BuildTime=${BUILD_TIME}" \
      -o /out/projection-worker ./cmd/projection-worker

FROM alpine:3.21
ARG GIT_COMMIT=unknown
ARG VERSION=dev
ARG BUILD_TIME=unknown
LABEL org.opencontainers.image.title="AegisDrive Cloud Workers" \
      org.opencontainers.image.description="AegisDrive cloud worker processes (evidence/anchor/settlement/projection/ota/v2x/dk/telemetry)" \
      org.opencontainers.image.vendor="AegisDrive" \
      org.opencontainers.image.revision="${GIT_COMMIT}" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.created="${BUILD_TIME}"
# CA certificates: the previous scratch runtime shipped none, breaking any TLS
# (MySQL/Redis TLS, HTTPS RPC). alpine provides a working cert store.
RUN apk add --no-cache ca-certificates tzdata sed
WORKDIR /app
# Runtime V1 entrypoint: materializes DATABASE_URL from the mounted MySQL
# password secret (RUNTIME-CONFIG-01 §6/§27).
COPY runtime/entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh
COPY --from=build /out/ota-worker /usr/local/bin/ota-worker
COPY --from=build /out/evidence-worker /usr/local/bin/evidence-worker
COPY --from=build /out/anchor-worker /usr/local/bin/anchor-worker
COPY --from=build /out/evidence-ingest-worker /usr/local/bin/evidence-ingest-worker
COPY --from=build /out/v2x-worker /usr/local/bin/v2x-worker
COPY --from=build /out/digital-key-worker /usr/local/bin/digital-key-worker
COPY --from=build /out/telemetry-worker /usr/local/bin/telemetry-worker
COPY --from=build /out/command-worker /usr/local/bin/command-worker
COPY --from=build /out/settlement-feedback-worker /usr/local/bin/settlement-feedback-worker
COPY --from=build /out/projection-worker /usr/local/bin/projection-worker
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["ota-worker"]

