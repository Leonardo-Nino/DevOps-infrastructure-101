package services

import (
	"log"
	"runtime"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/mem"
)

var (
	cpuUsage = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "custom_cpu_usage_percent",
		Help: "CPU usage as reported by gopsutil",
	})

	memUsage = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "custom_memory_used_percent",
		Help: "Memory usage as reported by gopsutil",
	})

	diskUsage = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "custom_disk_usage_percent",
		Help: "Disk usage percent of / as reported by gopsutil",
	})

	goroutines = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "custom_goroutines_total",
		Help: "Number of currently active goroutines",
	})

	HttpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "Duration of HTTP requests.",
		Buckets: prometheus.DefBuckets,
	}, []string{"path", "method", "status"})

	HttpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests",
	}, []string{"path", "method", "status"})
)

// Prime ensures these metric families exist on first scrape.
func primeHTTPMetrics() {
	// Create series for a couple of common label-sets with zero values.
	HttpRequestsTotal.WithLabelValues("/metrics", "GET", "200").Add(0)
	HttpRequestsTotal.WithLabelValues("/prometheus", "GET", "200").Add(0)

	// For a histogram, Observe(0) creates the series. (Or a tiny value.)
	HttpDuration.WithLabelValues("/metrics", "GET", "200").Observe(0)
	HttpDuration.WithLabelValues("/prometheus", "GET", "200").Observe(0)
}

func StartMetricsCollector() {

	// Prime once at startup
	primeHTTPMetrics()

	// Start a background goroutine to update metrics periodically
	go func() {
		for {

			HttpRequestsTotal.WithLabelValues("/test", "GET", "200").Inc()
			HttpDuration.WithLabelValues("/test", "GET", "200").Observe(0.01)

			cpuPercent, err := cpu.Percent(0, false)
			if err != nil {
				log.Printf("Error getting CPU usage: %v", err)
			} else if len(cpuPercent) > 0 {
				cpuUsage.Set(cpuPercent[0])
			}

			memInfo, err := mem.VirtualMemory()
			if err != nil {
				log.Printf("Error getting memory usage: %v", err)
			} else {
				memUsage.Set(memInfo.UsedPercent)
			}

			diskInfo, err := disk.Usage("/")
			if err != nil {
				log.Printf("Error getting disk usage: %v", err)
			} else {
				diskUsage.Set(diskInfo.UsedPercent)
			}

			goroutines.Set(float64(runtime.NumGoroutine()))

			time.Sleep(5 * time.Second)
		}
	}()
}
