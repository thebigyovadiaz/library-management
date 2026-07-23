package search

import (
	"strings"

	b "github.com/thebigyovadiaz/library-management/src/business/book"
)

// Strategy defines the interface for search strategies
type Strategy interface {
	Match(book *b.Book, query string) bool
}

// TitleSearch searches books by title
type TitleSearch struct{}

// Match implement method for TitleSearch
func (t TitleSearch) Match(book *b.Book, query string) bool {
	return strings.Contains(
		strings.ToLower(book.Title),
		strings.ToLower(query),
	)
}

// AuthorSearch searches books by author
type AuthorSearch struct{}

// Match implement method for AuthorSearch
func (a AuthorSearch) Match(book *b.Book, query string) bool {
	return strings.Contains(
		strings.ToLower(book.Author),
		strings.ToLower(query),
	)
}

// ISBNSearch searches books by ISBN (exact match)
type ISBNSearch struct{}

// Match implement method for ISBNSearch
func (i ISBNSearch) Match(book *b.Book, query string) bool {
	return book.ISBN == query
}
