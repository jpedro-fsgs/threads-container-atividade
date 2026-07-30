package metrics

import (
	"biblioteca/internal/events"
	"biblioteca/internal/library"
	"runtime"
	"time"
)

type Collector struct {
	startTime time.Time
	registry  *library.Registry
}

func NewCollector(registry *library.Registry) *Collector {
	return &Collector{
		startTime: time.Now(),
		registry:  registry,
	}
}

func (c *Collector) Collect() events.MetricsSnapshot {
	elapsed := time.Since(c.startTime)
	
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	
	reads, writes := c.registry.GetStats()
	activeReaders, _, writersWaiting, contentions, deadlock := c.registry.GetLockStats()
	
	totalOps := reads + writes
	var opsPerSecond float64
	if elapsed.Seconds() > 0 {
		opsPerSecond = float64(totalOps) / elapsed.Seconds()
	}
	
	// Race condition detection is done via go test -race, 
	// here we just return false for the simulated metric
	
	return events.MetricsSnapshot{
		Timestamp:        time.Now(),
		ElapsedTime:      elapsed,
		NumGoroutines:    runtime.NumGoroutine(),
		TotalOps:         totalOps,
		OpsPerSecond:     opsPerSecond,
		CPUUsagePercent:  0.0, // Hard to calculate purely in go without cgo or external libs accurately per process
		MemoryUsageMB:    float64(memStats.Alloc) / 1024 / 1024,
		ReadOps:          reads,
		WriteOps:         writes,
		ActiveReaders:    activeReaders,
		ActiveWriters:    writersWaiting, // Note: we only know if there's a writer by the wait queue and exclusive lock
		Contentions:      contentions,
		DeadlockDetected: deadlock,
		RaceDetected:     false,
	}
}
