package protocol

import (
	"context"
	"fmt"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"

	"p2p-network/node/status"
)

func NewSource() (host.Host, error) {
	h, err := libp2p.New() // ephemeral port, IPv4 + IPv6
	if err != nil {
		return nil, status.Wrap(status.CodeNodeCreate, "create source node", err)
	}
	return h, nil
}

func NewTarget(port int) (host.Host, error) {
	if port <= 0 || port > 65535 {
		return nil, status.New(status.CodeConfig, fmt.Sprintf("invalid port %d", port))
	}
	h, err := libp2p.New(
		libp2p.ListenAddrStrings(fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", port)),
	)
	if err != nil {
		return nil, status.Wrap(status.CodeListen, "create target node", err)
	}
	return h, nil
}

func Connect(ctx context.Context, from, to host.Host) error {
	info := peer.AddrInfo{ID: to.ID(), Addrs: to.Addrs()}
	if err := from.Connect(ctx, info); err != nil {
		return status.Wrap(status.CodeConnect, "connect source -> target", err)
	}
	return nil
}

func PeerCount(h host.Host) int { return len(h.Network().Peers()) }