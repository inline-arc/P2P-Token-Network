# AGENTS.md

## Repository

Go module `p2p-network` (Go 1.27.0). Small libp2p demo: two libp2p hosts
(`source` on an ephemeral port, `target` on `--target-port`) are created in one
process and source connects to target. No tests, CI, or task runner — plain `go`
toolchain only. `README.md` documents usage and exit codes.

## Commands

- Dependencies: `go mod download`
- Build: `go build ./...`
- Vet: `go vet ./...`
- Run: `go run ./cli [--target-port 8007] [--json] [--debug]`
- Stream demo: `go run ./cli stream --message "hi"`
- Help: `go run ./cli --help` (`-h` and `--help` exit 0)
- No tests exist yet; if you add one, `go test ./...` is the only test command.

## Layout and wiring

- `cli/main.go` — only `package main`: flags, signal context, `usage()` text,
  exit-code translation. All startup logic enters through `run(args)`.
- `node/status/` — the error/exit-code model. Every error leaving `runNode`
  must be a `*status.Error` (`status.New` / `status.Wrap`); anything else is
  reported as `INTERNAL` → exit 99. It also owns the stream status log book:
  `StreamEvent` (OPENED/SENT/CLOSED/RECEIVED/FAILED), `Status`, and the
  concurrency-safe `Book` (`NewBook`, `Record`, `Entries`). One shared `Book`
  per run keeps both nodes' events in real dataflow order.
- `node/network/protocol/` — libp2p host creation and `Connect`; returns
  `status` errors only. `stream.go` holds the `/hello/1.0.0` demo:
  `HelloProtocol`, `HandleHello(h, book, onMessage)` (target side) and
  `SendHello(ctx, from, to, msg, book)` (source side). Both take the shared
  `*status.Book` and record events there — do not log stream events in
  `protocol` or `cli`; `logs.Book` is the only renderer. The handler runs in a
  libp2p goroutine, so the CLI signals a channel from the callback and waits
  before exiting; keep that handshake or the message can be lost on exit.
- `node/network/logs/` — slog setup plus `logs.Err` and `logs.Book`. This is the
  only place `status` and `logs` are allowed to meet. Log an error exactly once,
  at the `run()` boundary — do not also log it where it is created.
- `node/interface/` — empty placeholder directory.

## Conventions an agent is likely to get wrong

- Exit codes are grouped, not per-error: `10` for 1000-range (config/setup),
  `20` for 2000-range (network), `99` otherwise. Add new codes to the
  constants *and* the `names` map in `node/status/status.go`.
- The flag set uses `SetOutput(io.Discard)`; `flag`'s own descriptions are never
  printed. User-facing help lives in `usage()` in `cli/main.go` — update it
  there when adding/removing flags.
- Unknown flags and stray positional args are rejected with exit `10` and a
  `Try '<prog> --help' for more information.` hint. Keep that behavior.
- Existing `.go` files use CRLF line endings except `cli/main.go`. `gofmt -l`
  flags the CRLF files; running `gofmt -w` rewrites whole files (huge diff).
  Match each file's existing line endings when editing.
- `--message` is required (no default) and must be a single line; empty or
  multi-line values exit `10`.
- Stream status changes are recorded, not logged inline: append a `status.Status`
  to the shared `status.Book`, then call `logs.Book(logger, book)` once. Status
  entries carry `status`/`role`/`protocol`/`from`/`to`/`message`/`err`.
- Logs go to stderr; `--json` only swaps the slog handler (text vs JSON).
