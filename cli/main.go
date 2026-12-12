package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"p2p-network/node/network/logs"
	node "p2p-network/node/network/protocol"
	"p2p-network/node/status"
)

const (
	// defTargetPort is the default TCP port the target host listens on.
	defTargetPort = 8007
	// fallbackName is used when os.Args[0] is empty.
	fallbackName = "p2p-network"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	prog := progName()

	fs := flag.NewFlagSet(prog, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // usage and errors are rendered below, not by flag

	port := fs.Int("target-port", defTargetPort, "TCP port for the target node to listen on")
	jsonOut := fs.Bool("json", false, "write logs as JSON instead of text")
	debug := fs.Bool("debug", false, "enable debug-level logging")
	help := fs.Bool("help", false, "show this help and exit")

	switch err := fs.Parse(args); {
	case errors.Is(err, flag.ErrHelp): // -h is handled by flag itself
		fmt.Fprint(os.Stdout, usage(prog))
		return 0
	case err != nil:
		fmt.Fprintf(os.Stderr, "%s: %v\n", prog, err)
		fmt.Fprintf(os.Stderr, "Try '%s --help' for more information.\n", prog)
		return status.CodeConfig.ExitCode()
	}

	if *help {
		fmt.Fprint(os.Stdout, usage(prog))
		return 0
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "%s: unexpected argument %q\n", prog, fs.Arg(0))
		fmt.Fprintf(os.Stderr, "Try '%s --help' for more information.\n", prog)
		return status.CodeConfig.ExitCode()
	}

	level := slog.LevelInfo
	if *debug {
		level = slog.LevelDebug
	}
	logger := logs.New(level, *jsonOut)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := runNode(ctx, logger, *port); err != nil {
		logs.Err(logger, "fatal", err) // log exactly once, here
		return status.ExitCode(err)    // code -> exit code
	}
	return 0
}

// progName returns the invoked binary name, falling back to a fixed name.
func progName() string {
	if len(os.Args) > 0 && os.Args[0] != "" {
		return filepath.Base(os.Args[0])
	}
	return fallbackName
}

// usage renders the full --help text for the program.
func usage(prog string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `%[1]s - connect a libp2p source node to a target node

Usage:
  %[1]s [flags]

Description:
  Starts a "source" host on an ephemeral port and a "target" host on
  --target-port, then connects source to target and logs each host's
  peer ID and multiaddrs. Logs are written to stderr.

Flags:
  --target-port int   TCP port for the target node to listen on (default %d)
  --json              write logs as JSON instead of text
  --debug             enable debug-level logging
  -h, --help          show this help and exit

Examples:
  %[1]s
  %[1]s --target-port 9000 --debug
  %[1]s --json 2>&1 | jq .

Exit codes:
  0    success
  10   config or setup error (bad flags, node creation, listen)
  20   network error (connect, addrinfo)
  99   internal error
`, prog, defTargetPort)
	return b.String()
}

func runNode(ctx context.Context, logger *slog.Logger, port int) error {
	src, err := node.NewSource()
	if err != nil {
		return err
	}
	defer src.Close()

	tgt, err := node.NewTarget(port)
	if err != nil {
		return err
	}
	defer tgt.Close()

	logs.Host(logger, src, "source")
	logs.Host(logger, tgt, "target")

	if err := node.Connect(ctx, src, tgt); err != nil {
		return err
	}

	logger.Info("connected", slog.String("role", "source"), slog.Int("peers", node.PeerCount(src)))
	logger.Info("connected", slog.String("role", "target"), slog.Int("peers", node.PeerCount(tgt)))
	return nil
}
