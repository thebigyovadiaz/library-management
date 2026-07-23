package data

import (
	b "github.com/thebigyovadiaz/library-management/src/business/book"
	u "github.com/thebigyovadiaz/library-management/src/business/user"
)

// LibraryData is a transfer object for JSON serialization
type LibraryData struct {
	Books []*b.Book `json:"books"`
	Users []*u.User `json:"users"`
}
