package tests

import (
	"testing"

	b "github.com/thebigyovadiaz/library-management/src/business/book"
	l "github.com/thebigyovadiaz/library-management/src/business/library"
	u "github.com/thebigyovadiaz/library-management/src/business/user"
)

// TestBorrowSuccess verifies that borrowing an available book succeeds
func TestBorrowSuccess(t *testing.T) {
	lib := l.NewLibrary()
	book := b.NewBook("B001", "Go Programming", "John Doe", "123-456")
	user := u.NewUser("U001", "Alice", "alice@test.com")
	lib.AddBook(book)
	lib.AddUser(user)

	err := lib.Borrow("U001", "B001")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if lib.Books["B001"].Available {
		t.Error("book should be unavailable after borrowing")
	}

	if len(lib.Users["U001"].BorrowedBooks) != 1 || lib.Users["U001"].BorrowedBooks[0] != "B001" {
		t.Error("user should have book in borrowed list")
	}
}

// TestBorrowUnavailable verifies that borrowing an unavailable book returns error
func TestBorrowUnavailable(t *testing.T) {
	lib := l.NewLibrary()
	book := b.NewBook("B001", "Go Programming", "John Doe", "123-456")
	book.Available = false
	user := u.NewUser("U001", "Alice", "alice@test.com")
	lib.AddBook(book)
	lib.AddUser(user)

	err := lib.Borrow("U001", "B001")
	if err == nil {
		t.Error("expected error for unavailable book")
	}
}

// TestBorrowInvalidUser verifies that borrowing with non-existent user returns error
func TestBorrowInvalidUser(t *testing.T) {
	lib := l.NewLibrary()
	book := b.NewBook("B001", "Go Programming", "John Doe", "123-456")
	lib.AddBook(book)

	err := lib.Borrow("U001", "B001")
	if err == nil {
		t.Error("expected error for invalid user")
	}
}

// TestReturnSuccess verifies that returning a borrowed book succeeds
func TestReturnSuccess(t *testing.T) {
	lib := l.NewLibrary()
	book := b.NewBook("B001", "Go Programming", "John Doe", "123-456")
	user := u.NewUser("U001", "Alice", "alice@test.com")
	lib.AddBook(book)
	lib.AddUser(user)

	lib.Borrow("U001", "B001")
	err := lib.Return("U001", "B001")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if !lib.Books["B001"].Available {
		t.Error("book should be available after returning")
	}
	if len(lib.Users["U001"].BorrowedBooks) != 0 {
		t.Error("user's borrowed list should be empty")
	}
}
