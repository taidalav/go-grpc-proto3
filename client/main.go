package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "proto"
)

const (
	defaultName = "World"
)

func getServerAddress() string {
	host := os.Getenv("GRPC_SERVER_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("GRPC_SERVER_PORT")
	if port == "" {
		port = "50051"
	}
	return fmt.Sprintf("%s:%s", host, port)
}

func main() {
	address := getServerAddress()
	log.Printf("Connecting to gRPC server at: %s", address)

	// Set up a connection to the gRPC server
	conn, err := grpc.Dial(address, grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Create clients for both services
	helloClient := pb.NewHelloServiceClient(conn)
	calculatorClient := pb.NewCalculatorServiceClient(conn)

	fmt.Println("========================================")
	fmt.Println("gRPC POC Client - Testing All RPC Types")
	fmt.Println("========================================\n")

	// Test 1: Unary RPC - SayHello
	fmt.Println("1. UNARY RPC: SayHello")
	testSayHello(helloClient)

	fmt.Println()

	// Test 2: Server Streaming RPC - StreamMessages
	fmt.Println("2. SERVER STREAMING RPC: StreamMessages")
	testStreamMessages(helloClient)

	fmt.Println()

	// Test 3: Unary RPC - Add
	fmt.Println("3. UNARY RPC: Add")
	testAdd(calculatorClient)

	fmt.Println()

	// Test 4: Server Streaming RPC - SumStream (Fibonacci)
	fmt.Println("4. SERVER STREAMING RPC: SumStream (Fibonacci)")
	testSumStream(calculatorClient)

	fmt.Println()

	// Test 5: Client Streaming RPC - Average
	fmt.Println("5. CLIENT STREAMING RPC: Average")
	testAverage(calculatorClient)

	fmt.Println()

	// Test 6: Bidirectional Streaming RPC - PingPong
	fmt.Println("6. BIDIRECTIONAL STREAMING RPC: PingPong")
	testPingPong(calculatorClient)

	fmt.Println("\n========================================")
	fmt.Println("All tests completed!")
	fmt.Println("========================================")
}

// =============================================================================
// Unary RPC: Single request, single response
// =============================================================================
func testSayHello(client pb.HelloServiceClient) {
	name := defaultName
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: name, Count: 3})
	if err != nil {
		log.Fatalf("SayHello failed: %v", err)
	}

	fmt.Printf("   Response: %s (Timestamp: %d)\n", resp.Message, resp.Timestamp)
}

// =============================================================================
// Server Streaming RPC: Server sends a stream of messages
// =============================================================================
func testStreamMessages(client pb.HelloServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.StreamMessages(ctx, &pb.HelloRequest{Name: "Client", Count: 5})
	if err != nil {
		log.Fatalf("StreamMessages failed: %v", err)
	}

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			fmt.Println("   Stream completed!")
			break
		}
		if err != nil {
			log.Fatalf("Stream error: %v", err)
		}
		fmt.Printf("   Received: %s\n", resp.Message)
	}
}

// =============================================================================
// Unary RPC: Simple addition
// =============================================================================
func testAdd(client pb.CalculatorServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.Add(ctx, &pb.AddRequest{A: 15.5, B: 27.3})
	if err != nil {
		log.Fatalf("Add failed: %v", err)
	}

	fmt.Printf("   Result: %.2f + %.2f = %.2f\n", 15.5, 27.3, resp.Result)
}

// =============================================================================
// Server Streaming RPC: Fibonacci sequence
// =============================================================================
func testSumStream(client pb.CalculatorServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	stream, err := client.SumStream(ctx, &pb.StreamRequest{Limit: 10})
	if err != nil {
		log.Fatalf("SumStream failed: %v", err)
	}

	fmt.Print("   Fibonacci sequence: ")
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			fmt.Println()
			fmt.Println("   Stream completed!")
			break
		}
		if err != nil {
			log.Fatalf("Stream error: %v", err)
		}
		fmt.Printf("%.0f ", resp.Value)
	}
}

// =============================================================================
// Client Streaming RPC: Client sends a stream, server returns average
// =============================================================================
func testAverage(client pb.CalculatorServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.Average(ctx)
	if err != nil {
		log.Fatalf("Average failed: %v", err)
	}

	// Send a stream of values
	values := []float64{10, 20, 30, 40, 50}
	fmt.Printf("   Sending values: %v\n", values)

	for _, v := range values {
		err := stream.Send(&pb.StreamRequest{Value: v})
		if err != nil {
			log.Fatalf("Send failed: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Close the send side and get the response
	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("CloseAndRecv failed: %v", err)
	}

	fmt.Printf("   Server calculated average: %.2f\n", resp.Value)
}

// =============================================================================
// Bidirectional Streaming RPC: Both client and server stream
// =============================================================================
func testPingPong(client pb.CalculatorServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.PingPong(ctx)
	if err != nil {
		log.Fatalf("PingPong failed: %v", err)
	}

	// Goroutine to receive responses
	done := make(chan struct{})
	go func() {
		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				fmt.Println("   Stream completed!")
				close(done)
				return
			}
			if err != nil {
				// Check if it's a grpc status error that means clean completion
				if s, ok := status.FromError(err); ok && s.Code() == codes.Canceled {
					// This is actually a clean completion
					fmt.Println("   Stream completed!")
					close(done)
					return
				}
				fmt.Printf("   Receive error (expected): %v\n", err)
				close(done)
				return
			}
			fmt.Printf("   Received: %s\n", resp.Pong)
		}
	}()

	// Send ping messages
	pings := []string{"Hello", "World", "gRPC", "Streaming"}
	for i, ping := range pings {
		err := stream.Send(&pb.PingPongRequest{Ping: ping, Sequence: int32(i + 1)})
		if err != nil {
			log.Fatalf("Send failed: %v", err)
		}
		fmt.Printf("   Sent: %s\n", ping)
	}

	// Close send side
	stream.CloseSend()

	// Wait for receive to complete
	<-done
}
