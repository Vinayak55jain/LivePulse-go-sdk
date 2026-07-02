package middleware

import (
	"log"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

type HealthMetric struct {
	CPU        float64 `json:"cpu"`
	Memory     float64 `json:"memory"`
	Disk       float64 `json:"disk"`
	Goroutines int     `json:"goroutines"`
}

// HealthClient handles sending system health metrics to the central server
type HealthClient struct {
	config       *Config
	client       *Client      // Shared WebSocket client
	lastMetrics  HealthMetric // Store last metric for viewing
	metricsCount int          // Track total metrics sent
}

// NewHealthClient creates a new health client and starts the health tracking
func NewHealthClient(config *Config) (*HealthClient, error) {
	// Use the shared multiplexed WebSocket client
	wsClient := NewClient(config)
	hc := &HealthClient{
		config: config,
		client: wsClient,
	}

	// Start the health metrics tracker
	hc.StartSystemHealthTracker()

	return hc, nil
}

// SendHealthMetric sends a single health metric to the central server via the multiplexed connection
func (hc *HealthClient) SendHealthMetric(metric HealthMetric) {
	// Store last metric for viewing
	hc.lastMetrics = metric
	hc.metricsCount++

	// Log to console for visibility
	log.Printf("📊 HEALTH METRIC [#%d] | CPU: %.2f%% | Memory: %.2f%% | Disk: %.2f%% | Goroutines: %d",
		hc.metricsCount, metric.CPU, metric.Memory, metric.Disk, metric.Goroutines)

	// Send to server via multiplexed WebSocket connection
	hc.client.Send("system_health", metric)
}

// GetLastMetric returns the most recent health metric collected
func (hc *HealthClient) GetLastMetric() HealthMetric {
	return hc.lastMetrics
}

// GetMetricsCount returns the total number of metrics collected
func (hc *HealthClient) GetMetricsCount() int {
	return hc.metricsCount
}

// StartSystemHealthTracker collects and sends system health metrics periodically
func (hc *HealthClient) StartSystemHealthTracker() {
	if !hc.config.Enabled {
		return
	}

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			cpuPercent, err := cpu.Percent(0, false)
			if err != nil {
				log.Printf("Failed to get CPU metrics: %v", err)
				continue
			}

			vmStat, err := mem.VirtualMemory()
			if err != nil {
				log.Printf("Failed to get memory metrics: %v", err)
				continue
			}

			// Path "/" works on Linux/macOS. For cross-platform we can check "." or fallback.
			// Checking "." gets the disk usage for the current volume.
			diskStat, err := disk.Usage(".")
			var diskUsage float64
			if err != nil {
				log.Printf("Failed to get disk metrics: %v", err)
			} else {
				diskUsage = diskStat.UsedPercent
			}

			metric := HealthMetric{
				CPU:        cpuPercent[0],
				Memory:     vmStat.UsedPercent,
				Disk:       diskUsage,
				Goroutines: runtime.NumGoroutine(),
			}

			hc.SendHealthMetric(metric)
		}
	}()
}

// Close closes the WebSocket connection
func (hc *HealthClient) Close() {
	if hc.client != nil {
		hc.client.Close()
	}
}
