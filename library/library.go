package library

import (
	"fmt"
	"sort"
)

// Book describes one book in the library
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores all books in a map. The key is the book ID
type Library struct {
	books map[string]Book
}

// NewLibrary creates an empty library
func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

// AddBook adds a book. It fails if the ID is already used
func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

// BorrowBook marks a book as borrowed
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

// ReturnBook marks a book as available again
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

// ListAvailableBooks returns only the books that are not borrowed
func (l *Library) ListAvailableBooks() []Book {
	var result []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			result = append(result, book)
		}
	}
	// A map has no fixed order, so we sort by ID to print the same order every time
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}
