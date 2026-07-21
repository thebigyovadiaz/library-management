package user

import "fmt"

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// NewUser constructor
func NewUser(id, name, email string) *User {
	return &User{
		ID:    id,
		Name:  name,
		Email: email,
	}
}

// Add a String() method
func (u *User) String() string {
	return fmt.Sprintf("User: %s (%s)", u.Name, u.Email)
}
