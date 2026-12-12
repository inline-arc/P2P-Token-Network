package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

func createSourceNode() (host.Host, error) {
	return libp2p.New()
}

func createTargetNode() (host.Host, error) {
	return libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/8007"),
	)
}

func connectToTargetNode(sourceNode, targetNode host.Host) error {
	targetInfo := peer.AddrInfo{
		ID:    targetNode.ID(),
		Addrs: targetNode.Addrs(),
	}
	return sourceNode.Connect(context.Background(), targetInfo)
}

func countNodesInNetwork(h host.Host) int {
	return len(h.Network().Peers())
}

func printHostInfo(label string, h host.Host) {
	fmt.Printf("-- %s --\n", label)
	fmt.Printf("ID: %s\n", h.ID())

	addrs := make([]string, 0, len(h.Addrs()))
	for _, a := range h.Addrs() {
		addrs = append(addrs, a.String())
	}
	fmt.Printf("Multiaddresses: %s\n", strings.Join(addrs, ", "))
}

func main() {
	src, err := createSourceNode()
	if err != nil {
		panic(err)
	}
	defer src.Close()

	tgt, err := createTargetNode()
	if err != nil {
		panic(err)
	}
	defer tgt.Close()

	printHostInfo("SOURCE NODE INFORMATION", src)
	printHostInfo("TARGET NODE INFORMATION", tgt)

	if err := connectToTargetNode(src, tgt); err != nil {
		panic(err)
	}

	fmt.Printf("Source node peers: %d\n", countNodesInNetwork(src))
}