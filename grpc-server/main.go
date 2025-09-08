package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "grpc-benchmark/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

type server struct {
	pb.UnimplementedBenchmarkServiceServer
}

func (s *server) ProcessRequest(ctx context.Context, req *pb.BenchmarkRequest) (*pb.BenchmarkResponse, error) {
	return &pb.BenchmarkResponse{
		Id:        req.Id,
		Name:      req.Name,
		Timestamp: req.Timestamp,
		Data:      req.Data,
		Success:   true,
	}, nil
}

func main() {
	port := ":50051"
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterBenchmarkServiceServer(s, &server{})

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	fmt.Printf("gRPC server listening on port %s\n", port)
	
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}