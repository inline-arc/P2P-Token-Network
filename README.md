# P2P-Network

A small libp2p demo in Go. It spins up two hosts in one process — a `source`
on an ephemeral port and a `target` on a fixed port — then dials source →
target and logs both peer IDs and multiaddrs.

## Requirements

- Go 1.27+

## Setup

Download the dependencies listed in `go.mod`:

```sh
go mod download
```

## Run

```sh
go run ./cli
```

Options:

```sh
go run ./cli --help
```

| Flag | Default | Description |
| --- | --- | --- |
| `--target-port` | `8007` | TCP port for the target node to listen on |
| `--json` | `false` | Write logs as JSON instead of text |
| `--debug` | `false` | Enable debug-level logging |
| `-h, --help` | | Show help and exit |

Example:

```sh
go run ./cli --target-port 9000 --debug
```

Logs are written to stderr; the process exits after source connects to target.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success |
| `10` | Config or setup error (bad flags, node creation, listen) |
| `20` | Network error (connect, addrinfo) |
| `99` | Internal error |

## Project layout

- `cli/` — entrypoint, flags, help text
- `node/status/` — error codes and exit-code mapping
- `node/network/protocol/` — libp2p host setup and connect
- `node/network/logs/` — slog setup and error logging
