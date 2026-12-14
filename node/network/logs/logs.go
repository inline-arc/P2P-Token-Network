package logs

import (
	"log/slog"
	"os"

	"github.com/libp2p/go-libp2p/core/host"

	"p2p-network/node/status"
)

// New builds a logger. jsonOut=true → JSONHandler (for piping / CI),
// false → TextHandler (human-readable key=value).
func New(level slog.Level, jsonOut bool) *slog.Logger {
	opts := &slog.HandlerOptions{Level: level}
	var h slog.Handler
	if jsonOut {
		h = slog.NewJSONHandler(os.Stderr, opts)
	} else {
		h = slog.NewTextHandler(os.Stderr, opts)
	}
	return slog.New(h)
}

// Addresses returns the host's multiaddrs as strings.
func Addresses(h host.Host) []string {
	addrs := h.Addrs()
	out := make([]string, len(addrs))
	for i, a := range addrs {
		out[i] = a.String()
	}
	return out
}

// Host logs a host's identity and multiaddrs under a role label.
func Host(l *slog.Logger, h host.Host, role string) {
	l.Info("host ready",
		slog.String("role", role),
		slog.String("id", h.ID().String()),
		slog.Any("addrs", Addresses(h)),
	)
}

// Err logs an error once at a boundary, including its status code and exit code.
// This is the only place status and logs meet.
func Err(l *slog.Logger, msg string, err error) {
	if err == nil {
		return
	}
	se := status.From(err)
	l.Error(msg,
		slog.String("code", se.Code.String()),
		slog.Int("exit", se.Code.ExitCode()),
		slog.String("err", se.Error()),
	)
}

// Book renders a status log book in order. It is the only renderer of stream
// status changes: status records, logs prints.
func Book(l *slog.Logger, b *status.Book) {
	for _, s := range b.Entries() {
		attrs := []any{
			slog.Time("at", s.At),
			slog.String("status", s.Event.String()),
			slog.String("role", s.Role),
			slog.String("protocol", s.Protocol),
			slog.String("from", s.From),
			slog.String("to", s.To),
		}
		if s.Message != "" {
			attrs = append(attrs, slog.String("message", s.Message))
		}
		if s.Err != nil {
			attrs = append(attrs, slog.String("err", s.Err.Error()))
		}
		if s.Event == status.StreamFailed {
			l.Error("stream status", attrs...)
			continue
		}
		l.Info("stream status", attrs...)
	}
}