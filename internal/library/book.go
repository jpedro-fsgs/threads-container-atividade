package library

import "fmt"

type BookStatus int

const (
	Available BookStatus = iota
	Borrowed
)

type Book struct {
	ID     int
	Title  string
	Author string
	Status BookStatus
}

func GenerateCatalog(size int) []Book {
	catalog := make([]Book, size)
	for i := 0; i < size; i++ {
		catalog[i] = Book{
			ID:     i + 1,
			Title:  fmt.Sprintf("Livro %d", i+1),
			Author: fmt.Sprintf("Autor %d", i+1),
			Status: Available,
		}
	}
	return catalog
}
