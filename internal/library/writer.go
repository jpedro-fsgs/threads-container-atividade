package library

import (
	"biblioteca/internal/events"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func SimulateWriter(id int, numOps int, registry *Registry, eventsChan chan<- events.Event, wg *sync.WaitGroup) {
	defer wg.Done()
	
	if eventsChan != nil {
		eventsChan <- events.Event{
			Type:        events.EventTypeStart,
			GoroutineID: id,
			IsWriter:    true,
			Message:     "Iniciando bibliotecário",
			Timestamp:   time.Now(),
		}
	}

	catalogSize := registry.GetCatalogSize()
	
	for i := 0; i < numOps; i++ {
		start := time.Now()
		
		op := rand.Intn(2)
		bookID := rand.Intn(catalogSize) + 1
		userID := rand.Intn(100) + 1
		
		if op == 0 {
			// Borrow book
			err := registry.BorrowBook(id, bookID, userID)
			
			if eventsChan != nil {
				msg := fmt.Sprintf("Emprestou Livro %d para Usuário %d", bookID, userID)
				if err != nil {
					msg = fmt.Sprintf("Falha ao emprestar Livro %d: %v", bookID, err)
				}
				eventsChan <- events.Event{
					Type:        events.EventTypeWrite,
					GoroutineID: id,
					IsWriter:    true,
					Message:     msg,
					Duration:    time.Since(start),
					Timestamp:   time.Now(),
				}
			}
		} else {
			// Return book
			err := registry.ReturnBook(id, bookID, userID)
			
			if eventsChan != nil {
				msg := fmt.Sprintf("Recebeu Livro %d do Usuário %d", bookID, userID)
				if err != nil {
					msg = fmt.Sprintf("Falha ao receber Livro %d: %v", bookID, err)
				}
				eventsChan <- events.Event{
					Type:        events.EventTypeWrite,
					GoroutineID: id,
					IsWriter:    true,
					Message:     msg,
					Duration:    time.Since(start),
					Timestamp:   time.Now(),
				}
			}
		}
		
		// Simulate processing time
		time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)
	}
	
	if eventsChan != nil {
		eventsChan <- events.Event{
			Type:        events.EventTypeFinish,
			GoroutineID: id,
			IsWriter:    true,
			Message:     "Bibliotecário finalizado",
			Timestamp:   time.Now(),
		}
	}
}
