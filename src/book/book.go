package book

// Book represents a book in the library
type Book struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	ISBN      string `json:"isbn"`
	Available bool   `json:"available"`
}

// NewBook creates a new Book with the given details
func NewBook(id, title, author, isbn string) *Book {
	return &Book{
		ID:        id,
		Title:     title,
		Author:    author,
		ISBN:      isbn,
		Available: true,
	}
}
