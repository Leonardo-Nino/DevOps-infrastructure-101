package models


type SytemInfo struct {
    Hostname     string             `json:"hostname"`
    OSType       string             `json:"os_type"`
    Architecture string             `json:"architecture"`
    CPUCores     int                `json:"cpu_cores"`
    CPUUsage     []float64          `json:"cpu_usage"`
    MemoryInfo   *MemoryInfo        `json:"memory_info"`
    DiskInfo     *DiskInfo          `json:"disk_info"`
    HostInfo     *host.InfoStat     `json:"host_info"`
    GoVersion    string             `json:"go_version"`
}

type MemoryInfo struct {
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Free      uint64  `json:"free"`
	usedPercent float64 `json:"used_percent"`
}

type DiskInfo struct {
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Free      uint64  `json:"free"`
	UsedPercent float64 `json:"used_percent"`
}

