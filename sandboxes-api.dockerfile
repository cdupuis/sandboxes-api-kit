# syntax=docker/dockerfile:1
# The kit ships text only, so it is staged on the builder's CPU and the
# overlay is the same on every platform.
FROM --platform=$BUILDPLATFORM debian:trixie-slim@sha256:a72b4433de1cf7d6bae0c4cee74d0547f58601a643b3375f070c51600d63b6b2 AS build
COPY skill/sandboxes-api /out/usr/share/sandboxes-api/sandboxes-api
COPY LICENSE /out/usr/share/doc/sandboxes-api-kit/LICENSE
RUN test -s /out/usr/share/sandboxes-api/sandboxes-api/SKILL.md \
 && chmod -R u=rwX,go=rX /out \
 && chown -R 0:0 /out

FROM scratch
COPY --from=build /out /
