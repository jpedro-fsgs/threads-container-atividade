package library

import (
	"biblioteca/internal/events"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func SimulateReader(id int, numOps int, registry *Registry, eventsChan chan<- events.Event, wg *sync.WaitGroup) {
	defer wg.Done()
	
	if eventsChan != nil {
		eventsChan <- events.Event{
			Type:        events.EventTypeStart,
			GoroutineID: id,
			IsWriter:    false,
			Message:     "Iniciando leitor",
			Timestamp:   time.Now(),
		}
	}

	catalogSize := registry.GetCatalogSize()
	
	for i := 0; i < numOps; i++ {
		start := time.Now()
		
		op := rand.Intn(2)
		if op == 0 {
			// Search book
			query := fmt.Sprintf("Livro %d", rand.Intn(catalogSize)+1)
			registry.SearchBooks(id, query)
			
			if eventsChan != nil {
				eventsChan <- events.Event{
					Type:        events.EventTypeRead,
					GoroutineID: id,
					IsWriter:    false,
					Message:     fmt.Sprintf("Buscou '%s'", query),
					Duration:    time.Since(start),
					Timestamp:   time.Now(),
				}
			}
		} else {
			// Check availability
			bookID := rand.Intn(catalogSize) + 1
			registry.CheckAvailability(id, bookID)
			
			if eventsChan != nil {
				eventsChan <- events.Event{
					Type:        events.EventTypeRead,
					GoroutineID: id,
					IsWriter:    false,
					Message:     fmt.Sprintf("Consultou disponibilidade do Livro %d", bookID),
					Duration:    time.Since(start),
					Timestamp:   time.Now(),
				}
			}
		}
		
		// Simulate reading time (very short to allow for many ops)
		time.Sleep(time.Duration(rand.Intn(5)) * time.Millisecond)
	}
	
	if eventsChan != nil {
		eventsChan <- events.Event{
			Type:        events.EventTypeFinish,
			GoroutineID: id,
			IsWriter:    false,
			Message:     "Leitor finalizado",
			Timestamp:   time.Now(),
		}
	}
}
