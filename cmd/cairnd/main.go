package main

import (
	"context"
	"log"
	"net"

	machinev1 "github.com/nikbonk/cairn-os/gen/go/machine/v1"
	"github.com/nikbonk/cairn-os/internal/machine"
	"google.golang.org/grpc"
)

type Server struct {
	machinev1.UnimplementedMachineServiceServer
}

func (s *Server) GetResources(ctx context.Context, req *machinev1.GetResourcesRequest) (*machinev1.GetResourcesResponse, error) {
	r, _ := machine.Collect()

	return &machinev1.GetResourcesResponse{CpuCount: r.CpuCount, MemoryBytes: r.MemoryBytesTotal, StorageBytes: r.StorageBytesTotal, MemoryBytesFree: r.MemoryBytesFree, StorageBytesFree: r.StorageBytesFree}, nil

}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	machinev1.RegisterMachineServiceServer(s, &Server{})

	log.Println("Server started on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
