package user

// User represents a library user
type User struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Email         string   `json:"email"`
	BorrowedBooks []string `json:"borrowed_books"`
}

// NewUser creates a new User with the given details
func NewUser(id, name, email string) *User {
	return &User{id, name, email, make([]string, 0)}
}
