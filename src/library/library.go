package library

import (
	"sort"

	b "github.com/thebigyovadiaz/library-management/src/book"
	s "github.com/thebigyovadiaz/library-management/src/search"
	u "github.com/thebigyovadiaz/library-management/src/user"
)

// Library manages collections of books and users
type Library struct {
	Books map[string]*b.Book `json:"books"`
	Users map[string]*u.User `json:"users"`
}

// NewLibrary creates a new Library with empty maps
func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]*b.Book),
		Users: make(map[string]*u.User),
	}
}

// AddBook adds a book to the library
func (l *Library) AddBook(book *b.Book) {
	l.Books[book.ID] = book
}

// AddUser adds a user to the library
func (l *Library) AddUser(user *u.User) {
	l.Users[user.ID] = user
}

// Search finds books matching the given strategy and query
func (l *Library) Search(strategy s.Strategy, query string) []*b.Book {
	var books []*b.Book

	for _, book := range l.Books {
		if strategy.Match(book, query) {
			books = append(books, book)
		}
	}

	sort.Slice(books, func(i, j int) bool {
		return books[i].ID < books[j].ID
	})

	return books
}
