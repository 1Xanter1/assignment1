package library

import "fmt"

type Book struct {
	id         string
	title      string
	author     string
	isBorrowed bool
}
type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(book Book) error {
	if _, exists := l.books[book.id]; exists {
		return fmt.Errorf("This book already exists")
	} else {
		l.books[book.id] = book
	}
	return nil
}
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("Book is not found")
	}
	if book.isBorrowed {
		return fmt.Errorf("This book is borrowed")
	}
	book.isBorrowed = true
	l.books[id] = book
	return nil
}
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("Book is not found")
	}
	if !book.isBorrowed {
		return fmt.Errorf("This book is not borrowed")
	}
	book.isBorrowed = false
	l.books[id] = book
	return nil
}
