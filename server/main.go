package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	pb "proto"
)

// Server implementation
type server struct {
	pb.UnimplementedHelloServiceServer
	pb.UnimplementedCalculatorServiceServer
}

// =============================================================================
// Hello Service Implementation
// =============================================================================

// SayHello - Unary RPC: Single request, single response
func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	log.Printf("Received Hello request from: %s", req.Name)
	return &pb.HelloResponse{
		Message:   fmt.Sprintf("Hello, %s! Welcome to gRPC POC.", req.Name),
		Timestamp: time.Now().Unix(),
	}, nil
}

// StreamMessages - Server Streaming RPC: Send multiple responses
func (s *server) StreamMessages(req *pb.HelloRequest, stream pb.HelloService_StreamMessagesServer) error {
	log.Printf("Starting stream for: %s (count: %d)", req.Name, req.Count)

	count := int(req.Count)
	if count <= 0 || count > 10 {
		count = 5 // Default to 5 if invalid
	}

	for i := 1; i <= count; i++ {
		err := stream.Send(&pb.HelloResponse{
			Message:   fmt.Sprintf("[%d/%d] Hello, %s! This is message %d.", i, count, req.Name, i),
			Timestamp: time.Now().Unix(),
		})
		if err != nil {
			return err
		}
		time.Sleep(500 * time.Millisecond) // Simulate some delay
	}

	return nil
}

// =============================================================================
// Calculator Service Implementation
// =============================================================================

// Add - Unary RPC: Simple addition
func (s *server) Add(ctx context.Context, req *pb.AddRequest) (*pb.AddResponse, error) {
	log.Printf("Addition request: %.2f + %.2f", req.A, req.B)
	result := req.A + req.B
	return &pb.AddResponse{Result: result}, nil
}

// SumStream - Server Streaming RPC: Send Fibonacci sequence
func (s *server) SumStream(req *pb.StreamRequest, stream pb.CalculatorService_SumStreamServer) error {
	limit := int(req.Limit)
	if limit <= 0 || limit > 50 {
		limit = 10 // Default to 10
	}

	log.Printf("Generating Fibonacci sequence up to limit: %d", limit)

	a, b := 0, 1
	for i := 0; i < limit; i++ {
		err := stream.Send(&pb.StreamResponse{Value: float64(a)})
		if err != nil {
			return err
		}
		a, b = b, a+b
		time.Sleep(300 * time.Millisecond)
	}

	return nil
}

// Average - Client Streaming RPC: Receive stream, return average
func (s *server) Average(stream pb.CalculatorService_AverageServer) error {
	log.Println("Starting to receive streamed values for averaging...")

	var values []float64
	for {
		req, err := stream.Recv()
		if err != nil {
			break // Stream ended
		}
		values = append(values, req.Value)
		log.Printf("Received value: %.2f", req.Value)
	}

	if len(values) == 0 {
		return stream.SendAndClose(&pb.StreamResponse{Value: 0})
	}

	// Calculate average
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	avg := sum / float64(len(values))

	log.Printf("Calculated average of %d values: %.2f", len(values), avg)
	return stream.SendAndClose(&pb.StreamResponse{Value: avg})
}

// PingPong - Bidirectional Streaming RPC: Echo with transformation
func (s *server) PingPong(stream pb.CalculatorService_PingPongServer) error {
	log.Println("Starting bidirectional ping-pong stream...")

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			// Client closed its send side - clean completion
			log.Println("Client stream ended - completion")
			return nil  // Return nil for clean completion
		}
		if err != nil {
			log.Println("Client stream ended with error")
			return err
		}

		log.Printf("Received ping #%d: %s", req.Sequence, req.Ping)

		// Transform and echo back
		response := &pb.PingPongResponse{
			Pong:      fmt.Sprintf("Pong #%d: %s!", req.Sequence, req.Ping),
			Sequence:  req.Sequence,
		}

		if err := stream.Send(response); err != nil {
			return err
		}
	}
}

func main() {
	port := 50051
	addr := fmt.Sprintf(":%d", port)

	// Create gRPC server
	s := grpc.NewServer()

	// Register services
	pb.RegisterHelloServiceServer(s, &server{})
	pb.RegisterCalculatorServiceServer(s, &server{})

	log.Printf("gRPC Server starting on port %d...", port)

	// Listen on port
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Graceful shutdown handling
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		<-quit
		log.Println("Shutting down server...")
		s.GracefulStop()
		log.Println("Server stopped")
	}()

	// Start serving
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
