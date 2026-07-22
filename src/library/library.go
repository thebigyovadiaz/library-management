package library

import (
	"encoding/json"
	"sort"

	b "github.com/thebigyovadiaz/library-management/src/book"
	d "github.com/thebigyovadiaz/library-management/src/data"
	s "github.com/thebigyovadiaz/library-management/src/search"
	u "github.com/thebigyovadiaz/library-management/src/user"
)

// Library manages books and users
type Library struct {
	books map[string]*b.Book
	users map[string]*u.User
}

// NewLibrary creates a new Library intance
func NewLibrary() *Library {
	return &Library{
		books: make(map[string]*b.Book),
		users: make(map[string]*u.User),
	}
}

// AddBook adds a book to the library
func (l *Library) AddBook(book *b.Book) {
	l.books[book.ID] = book
}

// AddUser adds a user to the library
func (l *Library) AddUser(user *u.User) {
	l.users[user.ID] = user
}

func (l *Library) ToJSON() string {
	// Collect all book IDs and sort them
	bookIDs := make([]string, 0, len(l.books))
	for id := range l.books {
		bookIDs = append(bookIDs, id)
	}
	sort.Strings(bookIDs)

	//Build a slice of books in sorted order
	books := make([]*b.Book, 0, len(l.books))
	for _, id := range bookIDs {
		books = append(books, l.books[id])
	}

	// Collect all user IDs and sort them
	userIDs := make([]string, 0, len(l.users))
	for id := range l.users {
		userIDs = append(userIDs, id)
	}
	sort.Strings(userIDs)

	// Build slice of users in sorted order
	users := make([]*u.User, 0, len(l.users))
	for _, id := range userIDs {
		users = append(users, l.users[id])
	}

	// Create a LibraryData struct
	data := d.LibraryData{
		Users: users,
		Books: books,
	}

	bytes, _ := json.MarshalIndent(data, "", " ")
	return string(bytes)
}

func (l *Library) FromJSON(jsonStr string) {
	// Unmarshall the JSON string into a LibraryData struct
	var data d.LibraryData
	json.Unmarshal([]byte(jsonStr), &data)

	// Clear existing maps
	l.books = make(map[string]*b.Book)
	l.users = make(map[string]*u.User)

	// Populate books map
	for _, book := range data.Books {
		l.books[book.ID] = book
	}

	// Populate users map
	for _, user := range data.Users {
		l.users[user.ID] = user
	}
}

// Search finds books matching the given strategy and query
func (l *Library) Search(strategy s.Strategy, query string) []*b.Book {
	var books []*b.Book

	for _, book := range l.books {
		if strategy.Match(book, query) {
			books = append(books, book)
		}
	}

	sort.Slice(books, func(i, j int) bool {
		return books[i].ID < books[j].ID
	})

	return books
}
