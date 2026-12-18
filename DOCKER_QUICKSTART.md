# gRPC POC - Docker Compose Quick Start

This directory contains a Go-based gRPC application. Use Docker Compose for the easiest setup.

## Prerequisites

- **Docker** installed on your machine
- **Docker Compose** (v2+) installed

## Quick Start

```bash
# Start the gRPC server and client
make docker-up

# View logs in real-time
make docker-logs

# Run only the server
docker compose up -d grpc-server

# Run only the client (after server is ready)
make docker-run-client

# Stop the application
make docker-down

# Stop and remove volumes
make docker-down-volumes
```

## Docker Compose Commands

| Command | Description |
|---------|-------------|
| `make docker-up` | Start all services |
| `make docker-down` | Stop services |
| `make docker-logs` | View logs in real-time |
| `make docker-run-client` | Run client only |
| `make clean` | Clean generated files |

## How It Works

The Docker Compose setup creates containers that:
1. Install the necessary dependencies (Go, protoc, gRPC plugins)
2. Generate the Protocol Buffer code
3. Run the gRPC server and client

The server listens on port `50051` and the client connects to it.

## Without Docker (Go Required)

If you don't want to use Docker:

```bash
make deps
make gen-proto
make server    # In one terminal
make client    # In another terminal
```

## Project Structure

```
grpc/
├── proto/
│   └── hello.proto          # Protocol Buffers definition
├── server/
│   └── main.go              # gRPC server implementation
├── client/
│   └── main.go              # Client demonstrating all RPC types
├── Makefile                 # Build and run commands
├── docker-compose.yaml      # Docker Compose configuration
└── go.mod                   # Go module file
```

## What This POC Demonstrates

| RPC Type | Method | Description |
|----------|--------|-------------|
| Unary | `SayHello`, `Add` | Simple request-response |
| Server Streaming | `StreamMessages`, `SumStream` | Server sends multiple messages |
| Client Streaming | `Average` | Client streams data, server calculates |
| Bidirectional | `PingPong` | Both sides stream simultaneously |

## Expected Output

```
========================================
gRPC POC Client - Testing All RPC Types
========================================

1. UNARY RPC: SayHello
   Response: Hello, World! Welcome to gRPC POC. (Timestamp: 1734393600)

2. SERVER STREAMING RPC: StreamMessages
   Received: [1/5] Hello, Client! This is message 1.
   Received: [2/5] Hello, Client! This is message 2.
   ...

========================================
All tests completed!
========================================
```

## Learn More

- [gRPC Documentation](https://grpc.io/docs/)
- [Protocol Buffers](https://developers.google.com/protocol-buffers)
- [Go gRPC Tutorial](https://grpc.io/docs/languages/go/quickstart/)
- [Docker Compose Docs](https://docs.docker.com/compose/)
