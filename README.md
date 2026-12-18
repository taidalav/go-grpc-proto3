# gRPC POC - Proof of Concept

A comprehensive gRPC application demonstrating all four RPC patterns with Go and Protocol Buffers.

## What is gRPC?

gRPC is a high-performance, open-source RPC (Remote Procedure Call) framework developed by Google. It allows clients to call methods on a server application on a different machine as if it were a local object.

### Key Features

| Feature | Description |
|---------|-------------|
| **IDL** | Uses Protocol Buffers (`.proto` files) to define services and messages |
| **Serialization** | Binary format (like JSON but smaller and faster) |
| **HTTP/2** | Built on HTTP/2 for streaming, header compression, and multiplexing |
| **Bi-directional Streaming** | Client and server can stream messages simultaneously |
| **Strong Typing** | Compile-time type safety via generated code |
| **Multiple Languages** | Generate clients/servers for 10+ languages from one `.proto` |
| **Authentication** | Built-in TLS support and token-based auth |

### The 4 gRPC RPC Types

| Type | Description | Use Case |
|------|-------------|----------|
| **Unary** | Single request, single response | Traditional API calls |
| **Server Streaming** | Single request, stream of responses | Real-time updates, logs |
| **Client Streaming** | Stream of requests, single response | Uploads, bulk operations |
| **Bidirectional Streaming** | Both sides stream | Chat, real-time collaboration |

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
├── go.mod                   # Go module file
└── README.md                # This file
```

## Prerequisites

- **Docker** (recommended) - or
- Go 1.22 or later
- `protoc` compiler (for local development)

## Quick Start with Docker Compose (Recommended)

```bash
cd /ext_data/workspace/grpc
make docker-up
```

The client will run, test all RPC types, and exit. The server continues running.

## Running Locally (With Go Installed)

If you have Go installed locally:

### 1. Install Dependencies

```bash
cd /ext_data/workspace/grpc
make deps
```

### 2. Generate Protocol Buffer Code

```bash
make gen-proto
```

This generates `hello.pb.go` and `hello_grpc.pb.go` from the `.proto` file.

### 3. Run the Server

```bash
make server
```

The server starts on port `50051`.

### 4. Run the Client (in a new terminal)

```bash
make client
```

The client calls all RPC methods and displays the results. **The client exits after completing all tests.**

### Testing Each RPC Type Individually

You can test each RPC type individually by modifying the `client/main.go` or using `grpcurl`:

```bash
# Install grpcurl to test manually
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Test Unary RPC (SayHello)
grpcurl -plaintext localhost:50051 grpcpoc.HelloService/SayHello

# Test Unary RPC (Add)
grpcurl -plaintext localhost:50051 grpcpoc.CalculatorService/Add

# Test Server Streaming (SumStream)
grpcurl -plaintext localhost:50051 grpcpoc.CalculatorService/SumStream
```

## Manual Local Setup (Without Make)

If you don't want to use the Makefile:

```bash
# Install dependencies
go mod download

# Generate protobuf code
protoc --go_out=. --go-grpc_out=. proto/hello.proto

# Run the server (in one terminal)
go run server/main.go

# Run the client (in another terminal)
go run client/main.go
```

## API Documentation

### HelloService

| Method | Type | Description |
|--------|------|-------------|
| `SayHello` | Unary | Sends a greeting to a named user |
| `StreamMessages` | Server Streaming | Sends multiple greetings over time |

### CalculatorService

| Method | Type | Description |
|--------|------|-------------|
| `Add` | Unary | Adds two numbers |
| `SumStream` | Server Streaming | Returns Fibonacci sequence |
| `Average` | Client Streaming | Calculates average of streamed values |
| `PingPong` | Bidirectional | Echoes messages back with transformation |

## Usage Examples

### Unary RPC (SayHello)

```go
resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: "Alice"})
fmt.Println(resp.Message)
```

### Server Streaming (StreamMessages)

```go
stream, _ := client.StreamMessages(ctx, &pb.HelloRequest{Name: "Bob", Count: 5})
for {
    msg, err := stream.Recv()
    if err == io.EOF { break }
    fmt.Println(msg.Message)
}
```

### Client Streaming (Average)

```go
stream, _ := client.Average(ctx)
for _, v := range values {
    stream.Send(&pb.StreamRequest{Value: v})
}
resp, _ := stream.CloseAndRecv()
fmt.Println(resp.Value)
```

### Bidirectional Streaming (PingPong)

```go
stream, _ := client.PingPong(ctx)
go func() {
    for {
        resp, _ := stream.Recv()
        fmt.Println(resp.Pong)
    }
}()
stream.Send(&pb.PingPongRequest{Ping: "Hello"})
```

## Why Use gRPC Over REST?

| Aspect | gRPC | REST (JSON) |
|--------|------|-------------|
| **Performance** | Binary protocol, faster | Text (JSON), slower |
| **Bandwidth** | Smaller payloads | Larger payloads |
| **Streaming** | Native support | Requires workarounds |
| **Development** | Strong typing, auto-generated code | Manual typing |
| **Web Browser** | Requires translation (gRPC-Web) | Native support |
| **Caching** | HTTP/2 does not cache | HTTP caching built-in |

### When to Use gRPC

- **Microservices** - Internal service-to-service communication
- **Real-time apps** - Chat, live updates, gaming
- **High-throughput** - Where performance matters
- **Polyglot systems** - Different languages share the same `.proto` definitions

### When to Use REST

- **Public APIs** - Browser compatibility
- **Caching required** - HTTP caching is automatic
- **Simple CRUD** - Well-supported by tooling
- **Human-readable** - JSON is debuggable in browser

## Protocol Buffers Basics

A `.proto` file defines:
1. **Syntax** - proto3 (modern) or proto2
2. **Package** - Namespace for generated code
3. **Messages** - Data structures
4. **Services** - RPC methods

Example message:
```proto
message User {
  string id = 1;
  string name = 2;
  int32 age = 3;
}
```

Each field has a unique number for binary encoding.

## Testing

### Running All Tests (Docker)

```bash
cd /ext_data/workspace/grpc
make docker-up
```

The client will:
1. Run all 6 RPC tests (2 Unary, 2 Server Streaming, 1 Client Streaming, 1 Bidirectional)
2. Exit with code 0 after all tests complete
3. The server continues running until you stop it

### Running Server Only (Docker)

```bash
# Start only the server
docker compose up -d grpc-server

# Run tests from host
make client
# or manually: go run client/main.go

# Stop the server
docker compose down
```

### Running Locally (Go)

```bash
# Terminal 1: Start server
make server

# Terminal 2: Run client
make client
```

### Expected Output

When running successfully, you should see:
- Server logs showing received requests
- Client showing all 4 RPC types working:
  - Unary: `SayHello` and `Add` return expected values
  - Server Streaming: `StreamMessages` returns 5 messages, `SumStream` returns Fibonacci
  - Client Streaming: `Average` calculates correctly (30.00)
  - Bidirectional: `PingPong` echoes with transformation

## Learn More

- [gRPC Documentation](https://grpc.io/docs/)
- [Protocol Buffers](https://developers.google.com/protocol-buffers)
- [Go gRPC Tutorial](https://grpc.io/docs/languages/go/quickstart/)

## License

MIT
