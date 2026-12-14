# P2P-Network

A small libp2p demo in Go. It spins up two hosts in one process — a `source`
on an ephemeral port and a `target` on a fixed port — then dials source →
target and logs both peer IDs and multiaddrs.

The `stream` command goes one step further: the target registers a
`/hello/1.0.0` stream handler, the source opens a stream and sends a message,
and the target reads and logs it.

## Requirements

- Go 1.27+

## Setup

Download the dependencies listed in `go.mod`:

```sh
go mod download
```

## Run

Connect source to target:

```sh
go run ./cli
```

Send a message over the `/hello/1.0.0` stream (`--message` is required):

```sh
go run ./cli stream --message "hello from cli"
```

Help:

```sh
go run ./cli --help
go run ./cli stream --help
```

| Flag | Commands | Default | Description |
| --- | --- | --- | --- |
| `--message` | `stream` | required | Message to send over the stream |
| `--target-port` | all | `8007` | TCP port for the target node to listen on |
| `--json` | all | `false` | Write logs as JSON instead of text |
| `--debug` | all | `false` | Enable debug-level logging |
| `-h, --help` | all | | Show help and exit |

Example:

```sh
go run ./cli stream --message "hello" --target-port 9000 --debug
```

Logs are written to stderr. The connect demo exits after source connects to
target; `stream` exits once the target has read the message. Stream progress is
recorded in a shared status log book (OPENED → SENT → RECEIVED → CLOSED, with
sender/receiver peer IDs) and printed by the logger.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success |
| `10` | Config or setup error (bad flags, node creation, listen) |
| `20` | Network error (connect, addrinfo) |
| `99` | Internal error |

## Project layout

- `cli/` — entrypoint, commands, flags, help text
- `node/status/` — error codes, exit-code mapping, stream status log book
- `node/network/protocol/` — libp2p host setup, connect, `/hello/1.0.0` stream
- `node/network/logs/` — slog setup and error logging
