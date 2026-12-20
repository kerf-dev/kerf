# syntax=docker/dockerfile:1.7
# Build context: repository root (see dev/scripts/tilt-deploy.sh and make/pricing.mk).
# Multi-arch: the Go stage runs on the build host and cross-compiles for the target
# platform, so `docker buildx build --platform linux/amd64,linux/arm64` needs no emulation.
# BIN=prebuilt (make release, make release-dry) copies the linux binaries that `make release-bins` built on
# the host into bin/linux_<arch>/, and BuildKit skips the build stage. The default builds them here.
ARG BIN=build
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd/pricing/ cmd/pricing/
COPY api/v1alpha1/ api/v1alpha1/
COPY internal/hub/hubapi/ internal/hub/hubapi/
COPY internal/hub/datasource/ internal/hub/datasource/
COPY internal/httpretry/ internal/httpretry/
COPY internal/pricing/ internal/pricing/
ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/pricing ./cmd/pricing

FROM scratch AS prebuilt
ARG TARGETARCH
COPY bin/linux_${TARGETARCH}/pricing /out/

FROM ${BIN} AS bin

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=bin /out/pricing /pricing
# Default price file for the static provider; the chart can mount another one over it.
COPY dev/prices.yaml /etc/kerf/prices.yaml
USER 65532:65532
EXPOSE 9090
ENTRYPOINT ["/pricing"]
