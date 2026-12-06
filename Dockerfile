ARG GO_VERSION=1.27
ARG ALPINE_VERSION=3.22

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
ARG BUILD_VERSION

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
    go build -trimpath \
      -ldflags="-s -w -X main.buildVersion=${BUILD_VERSION}" \
      -o /out/service ./cmd/service

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS goose

ARG TARGETOS
ARG TARGETARCH
ARG GOOSE_VERSION=v3.27.2

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -eu; \
    CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
      go install github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}; \
    bin="/go/bin/${TARGETOS}_${TARGETARCH}/goose"; \
    if [ ! -x "$bin" ]; then \
        bin=/go/bin/goose; \
    fi; \
    mkdir -p /out; \
    cp "$bin" /out/goose

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS health-probe

ARG TARGETOS
ARG TARGETARCH
ARG HEALTH_PROBE_VERSION=v0.4.39

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -eu; \
    CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
      go install github.com/grpc-ecosystem/grpc-health-probe@${HEALTH_PROBE_VERSION}; \
    bin="/go/bin/${TARGETOS}_${TARGETARCH}/grpc-health-probe"; \
    if [ ! -x "$bin" ]; then \
        bin=/go/bin/grpc-health-probe; \
    fi; \
    mkdir -p /out; \
    cp "$bin" /out/grpc-health-probe

FROM alpine:${ALPINE_VERSION} AS migrate

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=goose /out/goose /usr/local/bin/goose
COPY migrations /migrations

USER appuser

ENV GOOSE_DRIVER=postgres

ENTRYPOINT ["goose", "-dir", "/migrations"]
CMD ["up"]

FROM alpine:${ALPINE_VERSION} AS runtime

RUN apk add --no-cache ca-certificates \
    && addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=health-probe /out/grpc-health-probe /usr/local/bin/grpc-health-probe
COPY --from=build --chown=appuser:appgroup /out/service /app/service
COPY --chown=appuser:appgroup configs/config.yml /app/configs/config.yml

USER appuser

EXPOSE 50052

ENTRYPOINT ["/app/service"]