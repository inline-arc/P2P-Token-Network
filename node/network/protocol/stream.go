package protocol

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"

	"p2p-network/node/status"
)

// HelloProtocol is the stream protocol used for the hello demo.
const HelloProtocol protocol.ID = "/hello/1.0.0"

// HandleHello registers a stream handler for HelloProtocol on h. Each incoming
// stream carries one newline-terminated message; the status change is recorded
// in book and onMessage is called with the sender and the message.
func HandleHello(h host.Host, book *status.Book, onMessage func(from peer.ID, msg string)) {
	h.SetStreamHandler(HelloProtocol, func(s network.Stream) {
		from := s.Conn().RemotePeer()

		msg, err := bufio.NewReader(s).ReadString('\n')
		if err != nil && (msg == "" || !errors.Is(err, io.EOF)) {
			s.Reset()
			recordFailed(book, "target", from, h.ID(), err)
			return
		}
		_ = s.Close()

		msg = strings.TrimRight(msg, "\r\n")
		book.Record(status.Status{
			Event:    status.StreamReceived,
			Role:     "target",
			Protocol: string(HelloProtocol),
			From:     from.String(),
			To:       h.ID().String(),
			Message:  msg,
		})
		onMessage(from, msg)
	})
}

// SendHello opens a HelloProtocol stream to to and writes msg as one line,
// recording every status change in book. The stream is closed once the message
// is written.
func SendHello(ctx context.Context, from host.Host, to peer.ID, msg string, book *status.Book) error {
	s, err := from.NewStream(ctx, to, HelloProtocol)
	if err != nil {
		recordFailed(book, "source", from.ID(), to, err)
		return status.Wrap(status.CodeStream, "open hello stream", err)
	}
	book.Record(status.Status{
		Event:    status.StreamOpened,
		Role:     "source",
		Protocol: string(HelloProtocol),
		From:     from.ID().String(),
		To:       to.String(),
		Message:  msg,
	})

	if _, err := fmt.Fprintln(s, msg); err != nil {
		s.Reset()
		recordFailed(book, "source", from.ID(), to, err)
		return status.Wrap(status.CodeStream, "write hello stream", err)
	}
	book.Record(status.Status{
		Event:    status.StreamSent,
		Role:     "source",
		Protocol: string(HelloProtocol),
		From:     from.ID().String(),
		To:       to.String(),
		Message:  msg,
	})

	if err := s.Close(); err != nil {
		recordFailed(book, "source", from.ID(), to, err)
		return status.Wrap(status.CodeStream, "close hello stream", err)
	}
	book.Record(status.Status{
		Event:    status.StreamClosed,
		Role:     "source",
		Protocol: string(HelloProtocol),
		From:     from.ID().String(),
		To:       to.String(),
	})
	return nil
}

// recordFailed appends a FAILED status with its cause.
func recordFailed(book *status.Book, role string, from, to peer.ID, err error) {
	book.Record(status.Status{
		Event:    status.StreamFailed,
		Role:     role,
		Protocol: string(HelloProtocol),
		From:     from.String(),
		To:       to.String(),
		Err:      err,
	})
}
