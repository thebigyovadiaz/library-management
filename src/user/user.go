package user

type User struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Email         string   `json:"email"`
	BorrowedBooks []string `json:"borrowed_books"`
}

// NewUser constructor
func NewUser(id, name, email string) *User {
	return &User{
		ID:            id,
		Name:          name,
		Email:         email,
		BorrowedBooks: make([]string, 0),
	}
}
