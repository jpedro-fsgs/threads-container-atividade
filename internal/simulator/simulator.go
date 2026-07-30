package simulator

import (
	"biblioteca/internal/config"
	"biblioteca/internal/events"
	"biblioteca/internal/library"
	"biblioteca/internal/metrics"
	"encoding/json"
	"os"
	"sync"
	"time"
)

type Results struct {
	Mode         string
	TotalTime    time.Duration
	TotalOps     int64
	OpsPerSecond float64
	Contentions  int64
	FinalMetrics events.MetricsSnapshot
}

func Run(cfg config.Config, eventsChan chan<- events.Event, metricsChan chan<- events.MetricsSnapshot) (*Results, error) {
	// Initialize registry
	catalog := library.GenerateCatalog(50)
	
	// Ensure results dir exists
	os.MkdirAll("results", 0755)
	
	registry, err := library.NewRegistry(cfg.LogFile, catalog, eventsChan)
	if err != nil {
		return nil, err
	}
	defer registry.Close()

	collector := metrics.NewCollector(registry)
	
	done := make(chan struct{})
	if metricsChan != nil {
		go func() {
			ticker := time.NewTicker(100 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					// Don't block if the channel is full
					select {
					case metricsChan <- collector.Collect():
					default:
					}
				case <-done:
					return
				}
			}
		}()
	}

	var wg sync.WaitGroup
	
	startTime := time.Now()

	if cfg.Mode == config.Sequential {
		// Sequential execution: all ops in main thread
		// We'll simulate it by running one reader and one writer sequentially to do the total ops
		totalOpsPerType := (cfg.NumReaders + cfg.NumWriters) * cfg.OpsPerThread / 2
		
		wg.Add(2)
		// Run sequentially (not concurrently)
		library.SimulateReader(0, totalOpsPerType, registry, eventsChan, &wg)
		library.SimulateWriter(1, totalOpsPerType, registry, eventsChan, &wg)
		
	} else {
		// Concurrent execution
		for i := 0; i < cfg.NumReaders; i++ {
			wg.Add(1)
			go library.SimulateReader(i, cfg.OpsPerThread, registry, eventsChan, &wg)
		}
		for i := 0; i < cfg.NumWriters; i++ {
			wg.Add(1)
			go library.SimulateWriter(i+cfg.NumReaders, cfg.OpsPerThread, registry, eventsChan, &wg)
		}
	}

	wg.Wait()
	close(done)
	
	if eventsChan != nil {
		close(eventsChan)
	}
	
	finalMetrics := collector.Collect()
	finalMetrics.ElapsedTime = time.Since(startTime)
	if finalMetrics.ElapsedTime.Seconds() > 0 {
		finalMetrics.OpsPerSecond = float64(finalMetrics.TotalOps) / finalMetrics.ElapsedTime.Seconds()
	}
	
	modeStr := "concurrent"
	if cfg.Mode == config.Sequential {
		modeStr = "sequential"
	}

	results := &Results{
		Mode:         modeStr,
		TotalTime:    finalMetrics.ElapsedTime,
		TotalOps:     finalMetrics.TotalOps,
		OpsPerSecond: finalMetrics.OpsPerSecond,
		Contentions:  finalMetrics.Contentions,
		FinalMetrics: finalMetrics,
	}

	return results, nil
}

func (r *Results) SaveJSON(filename string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}
