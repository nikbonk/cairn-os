package main

import (
	"context"
	"log"
	"net"

	machinev1 "github.com/nikbonk/cairn-os/gen/go/machine/v1"
	"github.com/nikbonk/cairn-os/internal/machine"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	machinev1.UnimplementedMachineServiceServer
	collector machine.Collector
}

func (s *Server) GetResources(ctx context.Context, req *machinev1.GetResourcesRequest) (*machinev1.GetResourcesResponse, error) {
	r, err := s.collector.CollectResources(req.GetDiskPath())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to collect resources: %v", err)
	}

	return &machinev1.GetResourcesResponse{
			CpuCount:             r.CpuCount,
			MemoryBytes:          r.MemoryBytesTotal,
			StorageBytes:         r.StorageBytesTotal,
			MemoryBytesFree:      r.MemoryBytesFree,
			StorageBytesFree:     r.StorageBytesFree,
			MemoryBytesAvailable: r.MemoryBytesAvailable,
		},
		nil

}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	machinev1.RegisterMachineServiceServer(s, &Server{collector: &machine.HostCollector{}})

	log.Println("Server started on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
