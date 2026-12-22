# syntax=docker/dockerfile:1.7
# Kerf agent. Build context: repository root.
# Multi-arch: the Go stage runs on the build host and cross-compiles for the target
# platform, so `docker buildx build --platform linux/amd64,linux/arm64` needs no emulation.
# BIN=prebuilt (make release, make release-dry) copies the linux binaries that `make release-bins` built on
# the host into bin/linux_<arch>/, and BuildKit skips the build stage. The default builds them here.
ARG BIN=build
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=auto
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY api/ api/
COPY cmd/agent/ cmd/agent/
COPY internal/agent/ internal/agent/
COPY internal/health/ internal/health/
COPY internal/tunnel/ internal/tunnel/
ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/agent ./cmd/agent

FROM scratch AS prebuilt
ARG TARGETARCH
COPY bin/linux_${TARGETARCH}/agent /out/

FROM ${BIN} AS bin

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=bin /out/agent /agent
USER 65532:65532
ENTRYPOINT ["/agent"]
