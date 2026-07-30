package library

import (
	"biblioteca/internal/events"
	libsync "biblioteca/internal/sync"
	"fmt"
	"os"
	"sync/atomic"
)

type Registry struct {
	mu      *libsync.InstrumentedRWMutex
	file    *os.File
	catalog []Book
	
	// Metrics
	reads   atomic.Int64
	writes  atomic.Int64
}

func NewRegistry(filename string, catalog []Book, eventsChan chan<- events.Event) (*Registry, error) {
	file, err := os.OpenFile(filename, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	
	return &Registry{
		mu:      libsync.NewInstrumentedRWMutex(eventsChan),
		file:    file,
		catalog: catalog,
	}, nil
}

func (r *Registry) Close() error {
	return r.file.Close()
}

func (r *Registry) GetCatalogSize() int {
	return len(r.catalog)
}

func (r *Registry) SearchBooks(goroutineID int, query string) int {
	r.mu.RLock(goroutineID)
	defer r.mu.RUnlock(goroutineID)
	
	// Simulating search by iterating over the catalog
	count := 0
	for _, book := range r.catalog {
		if book.Title == query {
			count++
		}
	}
	r.reads.Add(1)
	return count
}

func (r *Registry) CheckAvailability(goroutineID int, bookID int) (Book, bool) {
	r.mu.RLock(goroutineID)
	defer r.mu.RUnlock(goroutineID)
	
	for _, book := range r.catalog {
		if book.ID == bookID {
			r.reads.Add(1)
			return book, true
		}
	}
	r.reads.Add(1)
	return Book{}, false
}

func (r *Registry) BorrowBook(goroutineID int, bookID int, userID int) error {
	r.mu.Lock(goroutineID)
	defer r.mu.Unlock(goroutineID)
	
	found := false
	for i, book := range r.catalog {
		if book.ID == bookID {
			if book.Status == Available {
				r.catalog[i].Status = Borrowed
				found = true
				break
			} else {
				return fmt.Errorf("book %d already borrowed", bookID)
			}
		}
	}
	
	if !found {
		return fmt.Errorf("book %d not found or not available", bookID)
	}
	
	logEntry := fmt.Sprintf("BORROW: Book %d by User %d\n", bookID, userID)
	_, err := r.file.WriteString(logEntry)
	if err != nil {
		return err
	}
	
	r.file.Sync()
	r.writes.Add(1)
	return nil
}

func (r *Registry) ReturnBook(goroutineID int, bookID int, userID int) error {
	r.mu.Lock(goroutineID)
	defer r.mu.Unlock(goroutineID)
	
	found := false
	for i, book := range r.catalog {
		if book.ID == bookID {
			if book.Status == Borrowed {
				r.catalog[i].Status = Available
				found = true
				break
			} else {
				return fmt.Errorf("book %d already available", bookID)
			}
		}
	}
	
	if !found {
		return fmt.Errorf("book %d not found or already available", bookID)
	}
	
	logEntry := fmt.Sprintf("RETURN: Book %d by User %d\n", bookID, userID)
	_, err := r.file.WriteString(logEntry)
	if err != nil {
		return err
	}
	
	r.file.Sync()
	r.writes.Add(1)
	return nil
}

func (r *Registry) GetStats() (int64, int64) {
	return r.reads.Load(), r.writes.Load()
}

func (r *Registry) GetLockStats() (int64, int64, int64, int64, bool) {
	return r.mu.GetStats()
}
