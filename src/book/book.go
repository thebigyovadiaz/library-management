package book

import "fmt"

type Book struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available bool   `json:"available"`
}

func NewBook(id, title, author string) *Book {
	return &Book{
		ID:        id,
		Title:     title,
		Author:    author,
		Available: true,
	}
}

func (b *Book) String() string {
	return fmt.Sprintf("[%s] %s by %s", b.ID, b.Title, b.Author)
}
