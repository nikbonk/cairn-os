package main

import (
	"context"
	"fmt"
	"log"

	machinev1 "github.com/nikbonk/cairn-os/gen/go/machine/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Did not connect: %v", err)
	}
	defer conn.Close()

	client := machinev1.NewMachineServiceClient(conn)
	resp, err := client.GetResources(context.Background(), &machinev1.GetResourcesRequest{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp)

}
