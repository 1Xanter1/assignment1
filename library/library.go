package library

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
