package events

import "time"

type EventType int

const (
	EventTypeStart EventType = iota
	EventTypeRead
	EventTypeWrite
	EventTypeWait
	EventTypeFinish
)

type Event struct {
	Type        EventType
	GoroutineID int
	IsWriter    bool
	Message     string
	WaitTime    time.Duration
	Duration    time.Duration
	Timestamp   time.Time
}

type MetricsSnapshot struct {
	Timestamp        time.Time
	ElapsedTime      time.Duration
	NumGoroutines    int
	TotalOps         int64
	OpsPerSecond     float64
	CPUUsagePercent  float64
	MemoryUsageMB    float64
	ReadOps          int64
	WriteOps         int64
	ActiveReaders    int64
	ActiveWriters    int64
	Contentions      int64
	DeadlockDetected bool
	RaceDetected     bool
}
