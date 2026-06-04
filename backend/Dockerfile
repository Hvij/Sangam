# syntax=docker/dockerfile:1.7
#
# Sangam backend image (multi-arch via buildx).
# Stages:
#   build  - Go 1.26 builder; vendored deps for hermetic, offline-friendly builds
#   runtime - debian:bookworm-slim with the two static binaries + migrations

ARG GO_VERSION=1.26
ARG DEBIAN_TAG=bookworm-slim

FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src

# Build args surfaced to ldflags so `sangam-server --version` is meaningful.
ARG SANGAM_VERSION=dev
ARG SANGAM_BUILD_SHA=unknown
ARG SANGAM_BUILD_DATE=unknown

# Copy module manifest + vendor first to maximise layer cache reuse on dep churn.
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .

ENV CGO_ENABLED=0 \
    GOFLAGS=-mod=vendor

RUN go build -trimpath \
        -ldflags "-s -w \
          -X github.com/sangam/sangam/backend/internal/version.Version=${SANGAM_VERSION} \
          -X github.com/sangam/sangam/backend/internal/version.BuildSHA=${SANGAM_BUILD_SHA} \
          -X github.com/sangam/sangam/backend/internal/version.BuildDate=${SANGAM_BUILD_DATE}" \
        -o /bin/sangam-server ./cmd/server \
 && go build -trimpath \
        -ldflags "-s -w" \
        -o /bin/sangam-migrate ./cmd/migrate

# ---

FROM debian:${DEBIAN_TAG} AS runtime

# Non-root runtime user; reduces blast radius if the process is compromised.
RUN groupadd --system --gid 65532 sangam \
 && useradd  --system --uid 65532 --gid 65532 --home-dir /nonexistent --no-create-home --shell /usr/sbin/nologin sangam \
 && apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates tini \
 && rm -rf /var/lib/apt/lists/*

COPY --from=build /bin/sangam-server  /usr/local/bin/sangam-server
COPY --from=build /bin/sangam-migrate /usr/local/bin/sangam-migrate
COPY migrations /var/lib/sangam/migrations

ENV SANGAM_MIGRATIONS_PATH=/var/lib/sangam/migrations \
    SANGAM_HTTP_ADDR=:8080

USER 65532:65532
EXPOSE 8080

# tini → PID 1; clean signal handling for graceful shutdown.
ENTRYPOINT ["/usr/bin/tini", "--", "/usr/local/bin/sangam-server"]
