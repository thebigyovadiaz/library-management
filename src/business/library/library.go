package library

import (
	"encoding/json"
	"errors"
	"sort"

	b "github.com/thebigyovadiaz/library-management/src/business/book"
	d "github.com/thebigyovadiaz/library-management/src/business/data"
	s "github.com/thebigyovadiaz/library-management/src/business/search"
	u "github.com/thebigyovadiaz/library-management/src/business/user"
)

// Library manages books and users
type Library struct {
	Books map[string]*b.Book
	Users map[string]*u.User
}

// NewLibrary creates a new Library intance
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

func (l *Library) ToJSON() string {
	// Collect all book IDs and sort them
	bookIDs := make([]string, 0, len(l.Books))
	for id := range l.Books {
		bookIDs = append(bookIDs, id)
	}
	sort.Strings(bookIDs)

	//Build a slice of books in sorted order
	books := make([]*b.Book, 0, len(l.Books))
	for _, id := range bookIDs {
		books = append(books, l.Books[id])
	}

	// Collect all user IDs and sort them
	userIDs := make([]string, 0, len(l.Users))
	for id := range l.Users {
		userIDs = append(userIDs, id)
	}
	sort.Strings(userIDs)

	// Build slice of users in sorted order
	users := make([]*u.User, 0, len(l.Users))
	for _, id := range userIDs {
		users = append(users, l.Users[id])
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
	l.Books = make(map[string]*b.Book)
	l.Users = make(map[string]*u.User)

	// Populate books map
	for _, book := range data.Books {
		l.Books[book.ID] = book
	}

	// Populate users map
	for _, user := range data.Users {
		l.Users[user.ID] = user
	}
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

func (l *Library) Borrow(userID, bookID string) error {
	user, exists := l.Users[userID]
	if !exists {
		return errors.New("user not found")
	}

	book, exists := l.Books[bookID]
	if !exists {
		return errors.New("book not found")
	}

	if !book.Available {
		return errors.New("book not available")
	}

	book.Available = false
	user.BorrowedBooks = append(user.BorrowedBooks, book.ID)
	return nil
}

func (l *Library) Return(userID, bookID string) error {
	user, exists := l.Users[userID]
	if !exists {
		return errors.New("user not found")
	}

	found := false
	for i, id := range user.BorrowedBooks {
		if id == bookID {
			user.BorrowedBooks = append(user.BorrowedBooks[:i], user.BorrowedBooks[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		return errors.New("book not borrowed by user")
	}

	if book, exists := l.Books[bookID]; exists {
		book.Available = true
	}

	return nil
}
