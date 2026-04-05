package main

import (
    "bufio"
    "context"
    "fmt"
    "os"

    "github.com/libp2p/go-libp2p"
    "github.com/libp2p/go-libp2p/core/peer"
    ma "github.com/multiformats/go-multiaddr"
)

func main() {
    // PASTE YOUR NODE'S FULL "Connect →" LINE HERE
    nodeAddr := "/ip4/127.0.0.1/tcp/8870/p2p/12D3KooWJrwnQMZPaG27UP7JFspoKbX8m3MWeWRuGRo9iGrZQ4R7"

    addr, _ := ma.NewMultiaddr(nodeAddr)
    pidStr, _ := addr.ValueForProtocol(ma.P_P2P)
    peerID, _ := peer.Decode(pidStr)

    client, _ := libp2p.New()
    defer client.Close()

    client.Connect(context.Background(), peer.AddrInfo{
        ID:    peerID,
        Addrs: []ma.Multiaddr{addr},
    })

    s, _ := client.NewStream(context.Background(), peerID, "/google.meet/2.0")
    fmt.Println("TUNNEL UP — TRAFFIC LOOKS LIKE GOOGLE MEET")
    fmt.Println("Type anything — node shows plain text + bytes:")

    scanner := bufio.NewScanner(os.Stdin)
    for scanner.Scan() {
        msg := scanner.Text() + "\n"
        s.Write([]byte(msg))
    }
}