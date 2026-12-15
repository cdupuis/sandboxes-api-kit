---
name: sandboxes-api
description: Manage the user's Docker cloud sandboxes through the Docker Sandboxes API (public-api.docker.com) - list, create, start, stop, delete, run commands, copy files, publish ports, snapshots, secrets, policies, schedules. Use when the user asks about their cloud sandboxes or wants one created, changed or used from here.
---

# Docker Sandboxes API

Base URL: `https://public-api.docker.com`. Every path starts with `/v0`.

## Authentication

The kit sets this up. `DOCKER_API_TOKEN` is a sentinel, and the sandbox proxy
puts the host's `sbx login` token on requests to `public-api.docker.com`.
Send the header below (or none); never echo, log or copy the variable.

```sh
API=https://public-api.docker.com
AUTH="Authorization: Bearer $DOCKER_API_TOKEN"
```

A 401 means the user's `sbx login` on the host has expired. Ask them to run
`sbx login` on the host; do not try to log in from inside the sandbox.

## sbxdemo

`sbxdemo` (in `~/.local/bin`) is a small Go program built on the official
Go SDK, github.com/docker/sandbox-sdk. It reads the token from
`DOCKER_API_TOKEN` on every request, so it works with the proxy's sentinel.

```sh
sbxdemo list            # ID, name and status of every sandbox
sbxdemo shell           # create an sbx/shell sandbox, run uname -a and id, delete it
sbxdemo shell -keep     # the same, but leave the sandbox running
```

Its source ships with the kit in `~/.local/share/sandboxes-api/src/sbxdemo`
(`main.go`, `go.mod`, `go.sum`; also under cmd/sbxdemo in
github.com/cdupuis/sandboxes-api-kit). Copy it somewhere writable and use it
as a starting point when writing Go against the API; it needs Go 1.27 and
network access to proxy.golang.org to build.

Run commands with `Cmd.Exec`, which is a single `POST /exec`. `Output`,
`Run`, `CombinedOutput` and `Attach` attach to the process over a WebSocket
(`/processes/{id}/interact`), and from inside a sandbox that handshake fails
with HTTP 400. The same goes for the interact route when you use curl. For anything else, use curl as below.

## Find out what the API can do

The API describes itself. Read it before using a route for the first time,
because request and response shapes change between releases:

```sh
curl -s -H "$AUTH" $API/v0/openapi > /tmp/sandboxes-openapi.json
jq -r '.paths | to_entries[] | .key as $p | .value | to_entries[]
  | select(.key|test("get|post|put|patch|delete"))
  | "\(.key|ascii_upcase) \($p)  \(.value.summary)"' /tmp/sandboxes-openapi.json
```

`GET /v0/features` lists the limits of every operation on this host.

Responses carry an `_info` string that says what to do next (for example,
which URL to poll). Read it.

## Common calls

List sandboxes (newest first; `filter` takes `display_name`, `kit_name`,
`id`, `status`, comma-separated, all must match):

```sh
curl -s -H "$AUTH" $API/v0/sandboxes | jq '.sandboxes[] | {id, display_name, status}'
curl -s -G -H "$AUTH" $API/v0/sandboxes --data-urlencode 'filter=status=running'
```

Pages: pass `limit=N`, then `page_cursor=<next_page_cursor>` until the
response has no `next_page_cursor`.

Get one:

```sh
curl -s -H "$AUTH" $API/v0/sandboxes/$ID
```

Create (without `kits` the default shell workload is used). Poll the
sandbox until `status` leaves `creating`/`starting`:

```sh
curl -s -H "$AUTH" -H 'content-type: application/json' \
  -X POST $API/v0/sandboxes -d '{"display_name":"scratch"}'
```

To compose kits, check the composition first with `POST /v0/kits/resolve`
and the same `kits` array you would send to create.

Run a command to completion (output is capped at 4 MiB; `incomplete` tells
you it was cut):

```sh
curl -s -H "$AUTH" -H 'content-type: application/json' \
  -X POST $API/v0/sandboxes/$ID/exec -d '{"cmd":["uname","-a"]}'
```

For long-running work use `POST /v0/sandboxes/$ID/processes` and read
`.../processes/{process_id}/output`.

Files:

```sh
curl -s -H "$AUTH" "$API/v0/sandboxes/$ID/files/content?path=/etc/os-release"
```

Stop, start, delete:

```sh
curl -s -H "$AUTH" -X POST $API/v0/sandboxes/$ID/stop
curl -s -H "$AUTH" -X POST $API/v0/sandboxes/$ID/start
curl -s -H "$AUTH" -X DELETE $API/v0/sandboxes/$ID
```

Long operations return an operation; follow it with
`GET /v0/operations/{operation_id}`.

Other resources under `/v0`: `images`, `volumes`, `snapshots`, `secrets`,
`policies`, `policy-logs`, `mcp-servers`, `schedules`, and per sandbox
`ports`, `network-policy`, `mcp-gateway`, `snapshots`. Check the OpenAPI
document for their shapes.

## Errors

Errors are JSON: `.error.code` (`invalid_argument`, `not_found`, `conflict`,
`unsupported`, ...), `.error.message`, often `.error.details.reason`, and
an `_info` hint. A 409 `conflict` with
`SANDBOX_NOT_RUNNING` means the sandbox is stopping or still starting; wait
and retry.

## Rules

- These are the user's real sandboxes. Ask before you
  create, stop, delete or change one, and before running commands in a
  sandbox you did not create in this session.
- Listing and reading are fine without asking.
- Delete what you created for a task when the task is done, if the user
  agreed to that.
