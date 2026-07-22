package data

import (
	b "github.com/thebigyovadiaz/library-management/src/book"
	u "github.com/thebigyovadiaz/library-management/src/user"
)

// LibraryData is a transfer object for JSON serialization
type LibraryData struct {
	Books []*b.Book `json:"books"`
	Users []*u.User `json:"users"`
}
