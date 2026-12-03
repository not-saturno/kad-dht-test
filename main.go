package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ipfs/go-cid"
	"github.com/libp2p/go-libp2p"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/protocol/ping"
)

func NewNode(bootstrap ...peer.AddrInfo) (host.Host, *dht.IpfsDHT) {
	h, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"),
		libp2p.Ping(true),
	)

	if err != nil {
		log.Fatal(err)
	}

	kad, err := dht.New(
		h,
		dht.ProtocolPrefix("/example"),
		dht.Mode(dht.ModeServer),
		dht.BootstrapPeers(bootstrap...),
	)

	if err != nil {
		log.Fatal(err)
	}

	return h, kad
}

func main() {
	ctx := context.Background()

	alice, aliceDHT := NewNode()

	defer alice.Close()
	defer aliceDHT.Close()

	bob, bobDHT := NewNode(peer.AddrInfo{ID: alice.ID(), Addrs: alice.Addrs()})
	defer bob.Close()
	defer bobDHT.Close()

	for aliceDHT.RoutingTable().Size() == 0 {
		time.Sleep(100 * time.Millisecond)
	}

	c := cid.MustParse("bafkreifzjut3te2nhyekklss27nh3k72ysco7y32koao5eei66wof36n5e")

	if err := aliceDHT.Provide(ctx, c, true); err != nil {
		log.Fatal(err)
	}

	fmt.Println("alice", alice.ID(), "provides", c)

	charlie, charlieDHT := NewNode(peer.AddrInfo{ID: bob.ID(), Addrs: bob.Addrs()})

	defer charlie.Close()
	defer charlieDHT.Close()

	for charlieDHT.RoutingTable().Size() == 0 {
		time.Sleep(100 * time.Millisecond)
	}

	for p := range charlieDHT.FindProvidersAsync(ctx, c, 1) {
		err := charlie.Connect(ctx, p)

		if err != nil {
			log.Fatal(err)
		}
		ch := ping.Ping(ctx, charlie, p.ID)

		for i := 0; i < 2; i++ {
			res := <-ch
			fmt.Println("Charlie Pinged: ", p.ID, " in ", res.RTT)
		}
	}
}
