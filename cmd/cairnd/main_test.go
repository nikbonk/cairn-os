package main

import (
	"context"
	"errors"
	"testing"

	machinev1 "github.com/nikbonk/cairn-os/gen/go/machine/v1"
	"github.com/nikbonk/cairn-os/internal/machine"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeCollector struct {
	resources func(string) (machine.Resources, error)
	gotPath   string
}

func (f *fakeCollector) CollectResources(diskPath string) (machine.Resources, error) {
	f.gotPath = diskPath
	return f.resources(diskPath)
}

func TestGetResources(t *testing.T) {
	cases := []struct {
		name       string
		diskPath   string
		fakeResult machine.Resources
		wantErr    bool
		fakeErr    error
	}{
		{
			name:     "success",
			diskPath: "/custom",
			fakeResult: machine.Resources{
				CpuCount:             4,
				MemoryBytesTotal:     1000,
				MemoryBytesFree:      200,
				MemoryBytesAvailable: 300,
				StorageBytesTotal:    5000,
				StorageBytesFree:     3500,
			},
			wantErr: false,
		},
		{
			name:     "collector error",
			diskPath: "/custom",
			wantErr:  true,
			fakeErr:  errors.New("boom"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeCollector{
				resources: func(string) (machine.Resources, error) {
					return tc.fakeResult, tc.fakeErr
				},
			}
			srv := &Server{collector: fake}

			req := &machinev1.GetResourcesRequest{DiskPath: tc.diskPath}
			resp, err := srv.GetResources(context.Background(), req)

			assert.Equal(t, tc.diskPath, fake.gotPath, "Expected server to forward path: %v instead got: %v", tc.diskPath, fake.gotPath)
			if tc.wantErr {
				require.Error(t, err, "Expected an error instead got none")
				require.Nil(t, resp, "Expected response on error to be nil")
				st, _ := status.FromError(err)
				assert.Equal(t, codes.Internal, st.Code(), "Expected gRPC status code to be: %v instead got: %v", codes.Internal, st.Code())
				assert.Contains(t, st.Message(), "boom", "Expected gRPC status message to contain: %v instead got: %v", tc.fakeErr, st.Message())
			} else {
				require.NoError(t, err, "Expected no error")
				assert.Equal(t, tc.fakeResult.CpuCount, resp.GetCpuCount(), "Expected CPUcount to contain: %v instead got: %v", tc.fakeResult.CpuCount, resp.GetCpuCount())
				assert.Equal(t, tc.fakeResult.MemoryBytesTotal, resp.GetMemoryBytes(), "Expected MemoryBytesTotal to contain: %v instead got: %v", tc.fakeResult.MemoryBytesTotal, resp.GetMemoryBytes())
				assert.Equal(t, tc.fakeResult.MemoryBytesFree, resp.GetMemoryBytesFree(), "Expected MemoryBytesFree to contain: %v instead got: %v", tc.fakeResult.MemoryBytesFree, resp.GetMemoryBytesFree())
				assert.Equal(t, tc.fakeResult.MemoryBytesAvailable, resp.GetMemoryBytesAvailable(), "Expected MemoryBytesAvailable to contain: %v instead got: %v", tc.fakeResult.MemoryBytesAvailable, resp.GetMemoryBytesAvailable())
				assert.Equal(t, tc.fakeResult.StorageBytesTotal, resp.GetStorageBytes(), "Expected StorageBytesTotal to contain: %v instead got: %v", tc.fakeResult.StorageBytesTotal, resp.GetStorageBytes())
				assert.Equal(t, tc.fakeResult.StorageBytesFree, resp.GetStorageBytesFree(), "Expected StorageBytesFree to contain: %v instead got: %v", tc.fakeResult.StorageBytesFree, resp.GetStorageBytesFree())
			}
		})
	}
}
