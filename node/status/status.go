package status

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Code int

const (
	CodeOK Code = 0

	CodeConfig     Code = 1000 // bad flags / invalid input
	CodeNodeCreate Code = 1001 // libp2p.New failed
	CodeListen     Code = 1002 // listen address invalid

	CodeConnect  Code = 2000
	CodeAddrInfo Code = 2001
	CodeStream   Code = 2002 // stream open / write / read

	CodeInternal Code = 9000
)

var names = map[Code]string{
	CodeOK: "OK", CodeConfig: "CONFIG", CodeNodeCreate: "NODE_CREATE",
	CodeListen: "LISTEN", CodeConnect: "CONNECT", CodeAddrInfo: "ADDR_INFO",
	CodeStream: "STREAM", CodeInternal: "INTERNAL",
}

func (c Code) String() string {
	if n, ok := names[c]; ok {
		return n
	}
	return fmt.Sprintf("CODE_%d", int(c))
}

// ExitCode maps a status code to a process exit code.
func (c Code) ExitCode() int {
	switch {
	case c == CodeOK:
		return 0
	case c >= 1000 && c < 2000:
		return 10 // config / setup
	case c >= 2000 && c < 3000:
		return 20 // network
	default:
		return 99 // unknown / internal
	}
}

type Error struct {
	Code Code
	Msg  string
	Err  error // root cause, if any
}

func (e *Error) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Msg)
	}
	return fmt.Sprintf("%s: %s: %v", e.Code, e.Msg, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

func New(c Code, msg string) *Error { return &Error{Code: c, Msg: msg} }

// Wrap returns nil if err is nil, so it is safe to use inline.
func Wrap(c Code, msg string, err error) *Error {
	if err == nil {
		return nil
	}
	return &Error{Code: c, Msg: msg, Err: err}
}

// From extracts a *status.Error; non-status errors become CodeInternal.
func From(err error) *Error {
	if err == nil {
		return nil
	}
	var se *Error
	if errors.As(err, &se) {
		return se
	}
	return &Error{Code: CodeInternal, Msg: "unexpected error", Err: err}
}

func CodeOf(err error) Code {
	if err == nil {
		return CodeOK
	}
	return From(err).Code
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	return CodeOf(err).ExitCode()
}

func Is(err error, c Code) bool { return CodeOf(err) == c }

// StreamEvent names one change in a stream's lifecycle. Stream code records
// events in a Book, which is the single track of stream status changes.
type StreamEvent string

const (
	StreamOpened   StreamEvent = "OPENED"
	StreamSent     StreamEvent = "SENT"
	StreamClosed   StreamEvent = "CLOSED"
	StreamReceived StreamEvent = "RECEIVED"
	StreamFailed   StreamEvent = "FAILED"
)

func (e StreamEvent) String() string { return string(e) }

// Status is one recorded stream status change.
type Status struct {
	At       time.Time
	Event    StreamEvent
	Role     string // "source" or "target"
	Protocol string
	From     string // peer ID
	To       string // peer ID
	Message  string
	Err      error
}

// Book is a concurrency-safe log book of stream status changes. Source and
// target share one Book so the recorded order is the real dataflow order.
type Book struct {
	mu      sync.Mutex
	entries []Status
}

func NewBook() *Book { return &Book{} }

// Record appends a status change; a zero At is stamped with time.Now.
func (b *Book) Record(s Status) {
	if s.At.IsZero() {
		s.At = time.Now()
	}
	b.mu.Lock()
	b.entries = append(b.entries, s)
	b.mu.Unlock()
}

// Entries returns a copy of the recorded statuses, oldest first.
func (b *Book) Entries() []Status {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Status, len(b.entries))
	copy(out, b.entries)
	return out
}