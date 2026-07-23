package cmd

import (
	"sort"
	"strings"

	b "github.com/thebigyovadiaz/library-management/src/business/book"
	l "github.com/thebigyovadiaz/library-management/src/business/library"
	u "github.com/thebigyovadiaz/library-management/src/business/user"
)

// Command interface defines the Execute method for all commands
type Command interface {
	Execute(lib *l.Library, args []string) string
}

// AddBookCommand handles adding books
type AddBookCommand struct{}

func (c *AddBookCommand) Execute(lib *l.Library, args []string) string {
	if len(args) < 4 {
		return "Error: insufficient arguments"
	}
	book := b.NewBook(args[0], args[1], args[2], args[3])
	lib.AddBook(book)
	return "Book added: " + book.Title
}

// AddUserCommand handles adding users
type AddUserCommand struct{}

func (c *AddUserCommand) Execute(lib *l.Library, args []string) string {
	if len(args) < 3 {
		return "Error: insufficient arguments"
	}
	user := u.NewUser(args[0], args[1], args[2])
	lib.AddUser(user)
	return "User added: " + user.Name
}

// BorrowCommand handles borrowing books
type BorrowCommand struct{}

func (c *BorrowCommand) Execute(lib *l.Library, args []string) string {
	if len(args) < 2 {
		return "Error: insufficient arguments"
	}
	err := lib.Borrow(args[0], args[1])
	if err != nil {
		return "Error: " + err.Error()
	}
	return "Borrowed: " + args[1]
}

// ReturnCommand handles returning books
type ReturnCommand struct{}

func (c *ReturnCommand) Execute(lib *l.Library, args []string) string {
	if len(args) < 2 {
		return "Error: insufficient arguments"
	}
	err := lib.Return(args[0], args[1])
	if err != nil {
		return "Error: " + err.Error()
	}
	return "Returned: " + args[1]
}

// ListBooksCommand handles listing all books
type ListBooksCommand struct{}

func (c *ListBooksCommand) Execute(lib *l.Library, args []string) string {
	if len(lib.Books) == 0 {
		return "No books"
	}
	var ids []string
	for id := range lib.Books {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var result []string
	for _, id := range ids {
		book := lib.Books[id]
		result = append(result, id+": "+book.Title)
	}
	return strings.Join(result, "\n")
}
