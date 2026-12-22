package machine

import (
	"cmp"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

type Resources struct {
	CpuCount             uint64
	MemoryBytesTotal     uint64
	MemoryBytesFree      uint64
	MemoryBytesAvailable uint64
	StorageBytesTotal    uint64
	StorageBytesFree     uint64
}

func (h *HostCollector) CollectResources(diskPath string) (Resources, error) {
	r := Resources{}

	cores, err := cpu.Counts(true)
	if err != nil {
		return Resources{}, err
	}
	r.CpuCount = uint64(cores)

	memStat, err := mem.VirtualMemory()
	if err != nil {
		return Resources{}, err
	}
	r.MemoryBytesTotal = memStat.Total
	r.MemoryBytesFree = memStat.Free
	r.MemoryBytesAvailable = memStat.Available

	diskStat, err := disk.Usage(cmp.Or(diskPath, "/sysroot"))
	if err != nil {
		return Resources{}, err
	}
	r.StorageBytesTotal = diskStat.Total
	r.StorageBytesFree = diskStat.Free

	return r, nil

}
