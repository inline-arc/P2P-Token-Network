package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"p2p-network/node/network/logs"
	node "p2p-network/node/network/protocol"
	"p2p-network/node/status"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("cli", flag.ContinueOnError)
	port := fs.Int("target-port", 8007, "target node listen port")
	jsonOut := fs.Bool("json", false, "emit JSON logs")
	debug := fs.Bool("debug", false, "enable debug logging")
	if err := fs.Parse(args); err != nil {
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