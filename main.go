package main

import (
    "fmt"

    "github.com/libp2p/go-libp2p"
    "github.com/libp2p/go-libp2p/core/network"
    ma "github.com/multiformats/go-multiaddr"
)

func main() {
    node, _ := libp2p.New()
    defer node.Close()

    fmt.Println("Phoenix dVPN Node — ACTIVE & UNBLOCKABLE")
    fmt.Println("Peer ID:", node.ID())
    for _, a := range node.Addrs() {
        full := a.Encapsulate(ma.StringCast("/p2p/" + node.ID().String()))
        fmt.Println("Connect →", full)
    }

    totalBytes := 0
    node.SetStreamHandler("/google.meet/2.0", func(s network.Stream) {
        fmt.Printf("Client connected: %s\n", s.Conn().RemotePeer())
        defer s.Close()

        buf := make([]byte, 2048)
        for {
            n, err := s.Read(buf)
            if n > 0 {
                totalBytes += n
                message := string(buf[:n])
                fmt.Printf("Message: %s", message)
                fmt.Printf("       → %d bytes (total relayed: %d)\n", n, totalBytes)
            }
            if err != nil {
                fmt.Println("Client disconnected")
                break
            }
        }
    })

    fmt.Println("Node ready. Waiting for client...")
    select {}
}