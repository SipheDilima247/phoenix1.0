# Phoenix

A simple Go project demonstrating a libp2p peer-to-peer tunnel.

## What it does

- `main.go` starts a libp2p node that prints its peer ID and reachable multiaddresses.
- The node listens for incoming streams on protocol `/google.meet/2.0`.
- When a client connects, the node receives plain-text messages, logs them, and tracks total bytes received.
- `client.go` creates a libp2p client that connects to a node using a full multiaddress and opens a stream on the same protocol.

## Files

- `main.go` - server/node implementation.
- `client.go` - client implementation.
- `go.mod` / `go.sum` - Go module dependencies.

## Requirements

- Go 1.25.4 or later
- Network access to connect libp2p peers

## Build

Build the server:

```bash
cd c:\Users\siphe\phoenix1.0
go build -o phoenix-node main.go
```

Build the client:

```bash
go build -o phoenix-client client.go
```

## Run

1. Start the server:

```bash
./phoenix-node
```

2. Copy the full `Connect →` multiaddress printed by the server.
3. Edit `client.go` and replace the placeholder `nodeAddr` with the server multiaddress.
4. Start the client:

```bash
./phoenix-client
```

5. Type any text in the client terminal. The server logs the received messages and byte count.

## Notes

- The two source files both define `package main` and separate `main()` functions, so build them individually.
- The protocol string `/google.meet/2.0` is used only as a libp2p stream identifier.
- This is a demonstration-level example, not a production-ready VPN or relay solution.
