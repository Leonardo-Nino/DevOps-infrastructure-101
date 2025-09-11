package services

import (
	"fmt"
	"infra/models"
	"log"
	"os"
	"runtime"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/mem"
)

func GetSystemInfo() (*models.SytemInfo, error) {
	//host name
	hostName, err := os.Hostname()
	if err != nil {
		log.Printf("failed to get hostname: %v", err)
		return nil, fmt.Errorf("failed to get hostname: %v", err)
	}
	//host info
	hostInfo, err := host.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to get host info: %v", err)
	}
	// architecture
	architecture := runtime.GOARCH
	//cpu cores
	cpuCores := runtime.NumCPU()
	//cpu usage
	cpuUsage, err := cpu.Percent(0, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get CPU usage: %v", err)
	}
	// memory info
	memoryInfo, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("failed to get memory info: %v", err)
	}
	// disk info
	diskInfo, err := disk.Usage("/")
	if err != nil {
		return nil, fmt.Errorf("failed to get disk info: %v", err)
	}

	return &models.SytemInfo{
		Hostname:     hostName,
		OSType:       hostInfo.OS,
		Architecture: architecture,
		CPUCores:     cpuCores,
		CPUUsage:     cpuUsage,
		MemoryInfo: &models.MemoryInfo{
			Total:       memoryInfo.Total,
			Used:        memoryInfo.Used,
			Free:        memoryInfo.Free,
			UsedPercent: memoryInfo.UsedPercent,
		},
		DiskInfo: &models.DiskInfo{
			Total:       diskInfo.Total,
			Used:        diskInfo.Used,
			Free:        diskInfo.Free,
			UsedPercent: diskInfo.UsedPercent,
		},
		HostInfo: hostInfo,
	}, nil

}
