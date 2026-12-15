# syntax=docker/dockerfile:1
# Cloud sandboxes accept a mixin only when its layers hold regular files
# under /home/agent and no links, so everything the kit ships lives there.

FROM --platform=$BUILDPLATFORM golang:1.27-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY cmd/sbxdemo/go.mod cmd/sbxdemo/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd/sbxdemo/ ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/home/agent/.local/bin/sbxdemo .

COPY skill/sandboxes-api /out/home/agent/.local/share/sandboxes-api/sandboxes-api
COPY LICENSE /out/home/agent/.local/share/doc/sandboxes-api-kit/LICENSE
# The source of sbxdemo, so the agent can read it and build on it.
COPY cmd/sbxdemo/main.go cmd/sbxdemo/go.mod cmd/sbxdemo/go.sum /out/home/agent/.local/share/sandboxes-api/src/sbxdemo/
RUN test -s /out/home/agent/.local/share/sandboxes-api/sandboxes-api/SKILL.md \
 && test -s /out/home/agent/.local/share/sandboxes-api/src/sbxdemo/main.go \
 && test -z "$(find /out -type l)" \
 && chmod -R u=rwX,go=rX /out \
 && chown -R 1000:1000 /out/home/agent \
 && chown 0:0 /out/home

# /home stays root-owned: an overlay's directory entry replaces the
# workload's. Everything under /home/agent belongs to the agent user.
FROM scratch
COPY --from=build /out/ /
