package main

import (
	"context"
	"errors"
	"net"
	"testing"

	machinev1 "github.com/nikbonk/cairn-os/gen/go/machine/v1"
	"github.com/nikbonk/cairn-os/internal/machine"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

func startTestServer(t *testing.T, collector machine.Collector) machinev1.MachineServiceClient {
	t.Helper()

	lis := bufconn.Listen(bufSize)
	srv := grpc.NewServer()
	machinev1.RegisterMachineServiceServer(srv, &Server{collector: collector})

	go func() {
		if err := srv.Serve(lis); err != nil {
			t.Errorf("server exited with error: %v", err)
		}
	}()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	return machinev1.NewMachineServiceClient(conn)
}

func TestGetResourcesGRPCSuccess(t *testing.T) {
	res := machine.Resources{
		CpuCount:             4,
		MemoryBytesTotal:     1000,
		MemoryBytesFree:      200,
		MemoryBytesAvailable: 300,
		StorageBytesTotal:    5000,
		StorageBytesFree:     3500}

	fake := &fakeCollector{resources: func(s string) (machine.Resources, error) {
		return res, nil
	}}

	client := startTestServer(t, fake)
	resp, err := client.GetResources(context.Background(), &machinev1.GetResourcesRequest{DiskPath: "/success"})

	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, uint64(4), resp.GetCpuCount(), "Expected CPUcount to contain: %v instead got: %v", res.CpuCount, resp.GetCpuCount())
	assert.Equal(t, uint64(1000), resp.GetMemoryBytes(), "Expected MemoryBytesTotal to contain: %v instead got: %v", res.MemoryBytesTotal, resp.GetMemoryBytes())
	assert.Equal(t, uint64(200), resp.GetMemoryBytesFree(), "Expected MemoryBytesFree to contain: %v instead got: %v", res.MemoryBytesFree, resp.GetMemoryBytesFree())
	assert.Equal(t, uint64(300), resp.GetMemoryBytesAvailable(), "Expected MemoryBytesAvailable to contain: %v instead got: %v", res.MemoryBytesAvailable, resp.GetMemoryBytesAvailable())
	assert.Equal(t, uint64(5000), resp.GetStorageBytes(), "Expected StorageBytesTotal to contain: %v instead got: %v", res.StorageBytesTotal, resp.GetStorageBytes())
	assert.Equal(t, uint64(3500), resp.GetStorageBytesFree(), "Expected StorageBytesFree to contain: %v instead got: %v", res.StorageBytesFree, resp.GetStorageBytesFree())
	assert.Equal(t, "/success", fake.gotPath, "Expected server to forward path: %v instead got: %v", "/success", fake.gotPath)
}

func TestGetResourcesGRPCError(t *testing.T) {
	fake := &fakeCollector{resources: func(s string) (machine.Resources, error) {
		return machine.Resources{}, errors.New("fail")
	}}

	client := startTestServer(t, fake)
	resp, err := client.GetResources(context.Background(), &machinev1.GetResourcesRequest{})

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code(), "Expected gRPC status code to be: %v instead got: %v", codes.Internal, st.Code())
	assert.Contains(t, st.Message(), "fail", "Expected gRPC status message to contain: %v instead got: %v", "fail", st.Message())

}
