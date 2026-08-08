FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
COPY vendor ./vendor
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/ota-worker ./cmd/ota-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/evidence-worker ./cmd/evidence-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/anchor-worker ./cmd/anchor-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/evidence-ingest-worker ./cmd/evidence-ingest-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/v2x-worker ./cmd/v2x-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/digital-key-worker ./cmd/digital-key-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/telemetry-worker ./cmd/telemetry-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/command-worker ./cmd/command-worker
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -buildvcs=false -o /out/settlement-feedback-worker ./cmd/settlement-feedback-worker

FROM scratch
WORKDIR /app
COPY --from=build /out/ota-worker /usr/local/bin/ota-worker
COPY --from=build /out/evidence-worker /usr/local/bin/evidence-worker
COPY --from=build /out/anchor-worker /usr/local/bin/anchor-worker
COPY --from=build /out/evidence-ingest-worker /usr/local/bin/evidence-ingest-worker
COPY --from=build /out/v2x-worker /usr/local/bin/v2x-worker
COPY --from=build /out/digital-key-worker /usr/local/bin/digital-key-worker
COPY --from=build /out/telemetry-worker /usr/local/bin/telemetry-worker
COPY --from=build /out/command-worker /usr/local/bin/command-worker
COPY --from=build /out/settlement-feedback-worker /usr/local/bin/settlement-feedback-worker
USER 65532:65532
ENTRYPOINT ["ota-worker"]

