package library

import "fmt"

type Book struct {
	Id         string
	Title      string
	Author     string
	IsBorrowed bool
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
	if _, exists := l.books[book.Id]; exists {
		return fmt.Errorf("This book already exists")
	} else {
		l.books[book.Id] = book
	}
	return nil
}
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("Book is not found")
	}
	if book.IsBorrowed {
		return fmt.Errorf("This book is borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("Book is not found")
	}
	if !book.IsBorrowed {
		return fmt.Errorf("This book is not borrowed")
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}
func (l *Library) ListAvailableBooks() []Book {
	var notBorrowed []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			notBorrowed = append(notBorrowed, book)
		}
	}
	return notBorrowed
}
