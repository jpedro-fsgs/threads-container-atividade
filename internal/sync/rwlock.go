package libsync

import (
	"biblioteca/internal/events"
	"sync"
	"sync/atomic"
	"time"
)

type InstrumentedRWMutex struct {
	mu               sync.RWMutex
	readCount        atomic.Int64
	writeWaiting     atomic.Int64
	readWaiting      atomic.Int64
	contentions      atomic.Int64
	deadlockDetected atomic.Bool
	events           chan<- events.Event
}

func NewInstrumentedRWMutex(eventsChan chan<- events.Event) *InstrumentedRWMutex {
	return &InstrumentedRWMutex{
		events: eventsChan,
	}
}

func (m *InstrumentedRWMutex) RLock(goroutineID int) {
	m.readWaiting.Add(1)
	start := time.Now()
	
	done := make(chan struct{})
	go func() {
		m.mu.RLock()
		close(done)
	}()
	
	select {
	case <-done:
		// OK
	case <-time.After(5 * time.Second):
		m.deadlockDetected.Store(true)
		<-done // Wait anyway to not leak
	}
	
	waitTime := time.Since(start)
	m.readWaiting.Add(-1)
	m.readCount.Add(1)
	if waitTime > time.Millisecond {
		m.contentions.Add(1)
	}
	
	if m.events != nil {
		m.events <- events.Event{
			Type:        events.EventTypeWait,
			GoroutineID: goroutineID,
			IsWriter:    false,
			Message:     "RLock obtido",
			WaitTime:    waitTime,
			Timestamp:   time.Now(),
		}
	}
}

func (m *InstrumentedRWMutex) RUnlock(goroutineID int) {
	m.readCount.Add(-1)
	m.mu.RUnlock()
}

func (m *InstrumentedRWMutex) Lock(goroutineID int) {
	m.writeWaiting.Add(1)
	start := time.Now()
	
	done := make(chan struct{})
	go func() {
		m.mu.Lock()
		close(done)
	}()
	
	select {
	case <-done:
		// OK
	case <-time.After(5 * time.Second):
		m.deadlockDetected.Store(true)
		<-done
	}
	
	waitTime := time.Since(start)
	m.writeWaiting.Add(-1)
	if waitTime > time.Millisecond {
		m.contentions.Add(1)
	}
	
	if m.events != nil {
		m.events <- events.Event{
			Type:        events.EventTypeWait,
			GoroutineID: goroutineID,
			IsWriter:    true,
			Message:     "Lock obtido",
			WaitTime:    waitTime,
			Timestamp:   time.Now(),
		}
	}
}

func (m *InstrumentedRWMutex) Unlock(goroutineID int) {
	m.mu.Unlock()
}

func (m *InstrumentedRWMutex) GetStats() (int64, int64, int64, int64, bool) {
	return m.readCount.Load(), m.readWaiting.Load(), m.writeWaiting.Load(), m.contentions.Load(), m.deadlockDetected.Load()
}
