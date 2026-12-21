package machine

import (
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/shirou/gopsutil/v4/disk"
)

type Resources struct {
	CpuCount          uint64
	MemoryBytesTotal  uint64
	MemoryBytesFree   uint64
	StorageBytesTotal uint64
	StorageBytesFree  uint64
}

func Collect() (Resources, error) {
	r := Resources{}

	cores, _ := cpu.Counts(true)
	r.CpuCount = uint64(cores)

	memStat, _ := mem.VirtualMemory()
	r.MemoryBytesTotal = memStat.Total
	r.MemoryBytesFree = memStat.Available

	diskStat, _ := disk.Usage("/")
	r.StorageBytesTotal = diskStat.Total
	r.StorageBytesFree = diskStat.Free

	return r, nil

}
