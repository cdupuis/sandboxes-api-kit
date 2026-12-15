# Docker Sandboxes API kit

Add this kit to a sandbox and the agent inside it can manage your Docker cloud sandboxes: list them, start and stop
them, create new ones, run commands in them and copy files in and out. It uses the login of your host's `sbx` session,
so there is no token to create, paste or rotate, and no credential ends up in the image or in the sandbox.

It is a mixin, so it goes on top of a workload such as `sbx/shell` or `sbx/claude` and keeps that workload's launch
command.

## Use

Log in on the host with `sbx login`, then add `--kit ghcr.io/cdupuis/sandboxes-api-kit:latest` when you create a
sandbox. Inside it, try:

```sh
curl -s https://public-api.docker.com/v0/sandboxes | jq '.sandboxes[] | {id, display_name, status}'
```

The workload needs `curl`. `jq` helps but is optional.

## What the kit declares

- A `credential@1` capability for the `sbx-login` service. `DOCKER_API_TOKEN` in the sandbox is a sentinel, and the
  sandbox proxy puts your current login token on requests to `public-api.docker.com`. This is the same contract the
  `sbx/scout-cli` kit uses for the Scout API.
- A `network-policy@1` rule that allows `public-api.docker.com:443` and nothing else.
- An agent skill, `sandboxes-api`, with the common calls and a pointer to `GET /v0/openapi`, which describes the rest of
  the API. Agents without skill support get a short version as agent context.

It also ships `sbxdemo` in `~/.local/bin`, a small Go program on the
[Docker Sandboxes SDK](https://github.com/docker/sandbox-sdk). `sbxdemo list` lists your sandboxes; `sbxdemo shell`
creates an `sbx/shell` sandbox, runs `uname -a` and `id` in it and deletes it again (`-keep` leaves it running). It reads
the token from `DOCKER_API_TOKEN` on every request and reports no expiry to the SDK, so the SDK sends the proxy's
sentinel as is instead of rejecting it for an `exp` claim in the past. Its source is in `cmd/sbxdemo` and ships with the
kit in `~/.local/share/sandboxes-api/src/sbxdemo`, so an agent can read it and start from it.

The token the proxy injects can do anything your account can do with cloud sandboxes, including deleting them. The skill
tells the agent to ask before it creates, stops, deletes or changes a sandbox, but that is an instruction to the agent,
not something the runtime enforces. Only add the kit to sandboxes where you are fine with that.

## Build

`sandboxes-api.yaml` is the kit descriptor and `sandboxes-api.dockerfile` builds its content. Everything the kit ships
is a regular file under `/home/agent`, because cloud sandboxes refuse a mixin with anything else in its layers. To build
locally:

```sh
docker buildx build -f sandboxes-api.yaml \
  --build-arg BUILDKIT_SYNTAX=docker.io/docker/sandbox-kit:3.0.0-m.14 \
  --output type=oci,dest=kit.tar .
```

On every push, `.github/workflows/publish-kit.yaml` builds `linux/amd64` and `linux/arm64`, pushes to
`ghcr.io/cdupuis/sandboxes-api-kit` with SBOM and provenance, and checks the result with `kit-tck`. Only `main` moves
`latest`.

## License

Apache-2.0.
