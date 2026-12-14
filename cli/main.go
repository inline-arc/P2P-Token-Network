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
	"time"

	"github.com/libp2p/go-libp2p/core/peer"

	"p2p-network/node/network/logs"
	node "p2p-network/node/network/protocol"
	"p2p-network/node/status"
)

const (
	// defTargetPort is the default TCP port the target host listens on.
	defTargetPort = 8007
	// streamTimeout bounds how long the CLI waits for the target to read.
	streamTimeout = 5 * time.Second
	// fallbackName is used when os.Args[0] is empty.
	fallbackName = "p2p-network"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// config holds flags shared by every command.
type config struct {
	targetPort int
	json       bool
	debug      bool
}

func registerCommon(fs *flag.FlagSet, c *config) {
	fs.IntVar(&c.targetPort, "target-port", defTargetPort, "TCP port for the target node to listen on")
	fs.BoolVar(&c.json, "json", false, "write logs as JSON instead of text")
	fs.BoolVar(&c.debug, "debug", false, "enable debug-level logging")
}

func run(args []string) int {
	prog := progName()

	// Command dispatch: a leading non-flag word selects a command.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "stream":
			return runStream(prog, args[1:])
		default:
			fmt.Fprintf(os.Stderr, "%s: unknown command %q\n", prog, args[0])
			fmt.Fprintf(os.Stderr, "Try '%s --help' for more information.\n", prog)
			return status.CodeConfig.ExitCode()
		}
	}

	var cfg config
	fs := flag.NewFlagSet(prog, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // usage and errors are rendered below, not by flag
	registerCommon(fs, &cfg)

	if exit, done := parseFlags(fs, args, func() string { return usage(prog) }); done {
		return exit
	}

	logger := logs.New(level(cfg.debug), cfg.json)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := runNode(ctx, logger, cfg.targetPort); err != nil {
		logs.Err(logger, "fatal", err) // log exactly once, here
		return status.ExitCode(err)    // code -> exit code
	}
	return 0
}

func runStream(prog string, args []string) int {
	var cfg config
	fs := flag.NewFlagSet(prog+" stream", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	registerCommon(fs, &cfg)
	message := fs.String("message", "", "message to send over the stream (required)")

	if exit, done := parseFlags(fs, args, func() string { return streamUsage(prog) }); done {
		return exit
	}

	msg := strings.TrimSpace(*message)
	if msg == "" {
		fmt.Fprintf(os.Stderr, "%s stream: --message is required\n", prog)
		fmt.Fprintf(os.Stderr, "Try '%s stream --help' for more information.\n", prog)
		return status.CodeConfig.ExitCode()
	}
	if strings.ContainsRune(msg, '\n') {
		fmt.Fprintf(os.Stderr, "%s stream: --message must be a single line\n", prog)
		return status.CodeConfig.ExitCode()
	}

	logger := logs.New(level(cfg.debug), cfg.json)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := runStreamNode(ctx, logger, cfg.targetPort, msg); err != nil {
		logs.Err(logger, "fatal", err)
		return status.ExitCode(err)
	}
	return 0
}

// parseFlags parses fs, registering --help. It prints usage that the caller
// provides and reports usage errors uniformly for every command. When done is
// true the caller should return exit.
func parseFlags(fs *flag.FlagSet, args []string, usage func() string) (exit int, done bool) {
	help := fs.Bool("help", false, "show this help and exit")

	err := fs.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp): // -h
		fmt.Fprint(os.Stdout, usage())
		return 0, true
	case err != nil:
		fmt.Fprintf(os.Stderr, "%s: %v\n", fs.Name(), err)
		fmt.Fprintf(os.Stderr, "Try '%s --help' for more information.\n", fs.Name())
		return status.CodeConfig.ExitCode(), true
	case *help:
		fmt.Fprint(os.Stdout, usage())
		return 0, true
	case fs.NArg() > 0:
		fmt.Fprintf(os.Stderr, "%s: unexpected argument %q\n", fs.Name(), fs.Arg(0))
		fmt.Fprintf(os.Stderr, "Try '%s --help' for more information.\n", fs.Name())
		return status.CodeConfig.ExitCode(), true
	}
	return 0, false
}

// level maps --debug to a slog level.
func level(debug bool) slog.Level {
	if debug {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

// progName returns the invoked binary name, falling back to a fixed name.
func progName() string {
	if len(os.Args) > 0 && os.Args[0] != "" {
		return filepath.Base(os.Args[0])
	}
	return fallbackName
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

// runStreamNode wires the /hello/1.0.0 handler on the target, connects source
// to target, sends one message, and waits until the target has read it. Both
// nodes record their status changes in one shared log book.
func runStreamNode(ctx context.Context, logger *slog.Logger, port int, message string) error {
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

	book := status.NewBook()
	received := make(chan struct{}, 1)
	node.HandleHello(tgt, book, func(peer.ID, string) {
		select {
		case received <- struct{}{}:
		default:
		}
	})

	logs.Host(logger, src, "source")
	logs.Host(logger, tgt, "target")

	if err := node.Connect(ctx, src, tgt); err != nil {
		return err
	}

	if err := node.SendHello(ctx, src, tgt.ID(), message, book); err != nil {
		logs.Book(logger, book)
		return err
	}

	waitCtx, cancel := context.WithTimeout(ctx, streamTimeout)
	defer cancel()
	select {
	case <-waitCtx.Done():
		logs.Book(logger, book)
		return status.Wrap(status.CodeStream, "wait for stream message", waitCtx.Err())
	case <-received:
	}

	logs.Book(logger, book)
	return nil
}

// usage renders the full --help text for the program.
func usage(prog string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `%[1]s - connect a libp2p source node to a target node

Usage:
  %[1]s [flags]
  %[1]s stream [flags]

Commands:
  stream   connect, then send one message over the /hello/1.0.0 stream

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
  %[1]s stream --message "hello from cli"
  %[1]s --json 2>&1 | jq .

Exit codes:
  0    success
  10   config or setup error (bad flags, node creation, listen)
  20   network error (connect, addrinfo, stream)
  99   internal error
`, prog, defTargetPort)
	return b.String()
}

// streamUsage renders the --help text for the stream command.
func streamUsage(prog string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `%[1]s stream - send a message from source to target over a libp2p stream

Usage:
  %[1]s stream [flags]

Description:
  Starts a "source" host and a "target" host, registers the /hello/1.0.0
  stream handler on the target, connects source to target, then writes
  --message to a new stream. The target reads one line, logs the sender and
  message, and the process exits once the read completes. --message is
  required: there is no pre-coded default.

Flags:
  --message string    message to send over the stream (required)
  --target-port int   TCP port for the target node to listen on (default %d)
  --json              write logs as JSON instead of text
  --debug             enable debug-level logging
  -h, --help          show this help and exit

Examples:
  %[1]s stream --message "hello from cli"
  %[1]s stream --message "hi" --target-port 9000

Exit codes:
  0    success
  10   config or setup error (bad flags, node creation, listen)
  20   network error (connect, addrinfo, stream)
  99   internal error
`, prog, defTargetPort)
	return b.String()
}
