package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	machinev1 "github.com/nikbonk/cairn-os/gen/go/machine/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	diskPathPtr := flag.String("disk-path", "", "Path to disk to show stats for")

	flag.Parse()

	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	r := machinev1.GetResourcesRequest{
		DiskPath: *diskPathPtr,
	}

	client := machinev1.NewMachineServiceClient(conn)
	resp, err := client.GetResources(context.Background(), &r)
	if err != nil {
		st, isStatus := status.FromError(err)
		if !isStatus {
			log.Fatalf("rpc failed: %v", err)
		}

		switch st.Code() {
		case codes.Internal:
			log.Fatalf("server error: %v", st.Message())
		default:
			log.Fatalf("rpc failed: %v", st.Message())

		}
	}

	fmt.Println(resp)

}
