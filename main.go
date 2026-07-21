package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/thebigyovadiaz/library-management/src/book"
	"github.com/thebigyovadiaz/library-management/src/user"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Number of books
	numBooksStr, _ := reader.ReadString('\n')
	numBooks, _ := strconv.Atoi(strings.TrimSpace(numBooksStr))

	// Slice to store books
	books := make([]*book.Book, 0)

	// Read each book's information and create Book objects using NewBook
	for range numBooks {
		id, _ := reader.ReadString('\n')
		id = strings.TrimSpace(id)
		title, _ := reader.ReadString('\n')
		title = strings.TrimSpace(title)
		author, _ := reader.ReadString('\n')
		author = strings.TrimSpace(author)

		// New book and add it to your slice
		newBook := book.NewBook(id, title, author)
		books = append(books, newBook)
	}

	// Number of users
	numUsersStr, _ := reader.ReadString('\n')
	numUsers, _ := strconv.Atoi(strings.TrimSpace(numUsersStr))

	// Slice to store users
	users := make([]*user.User, 0)

	// Read each user's information and create User objects using NewUser
	for range numUsers {
		id, _ := reader.ReadString('\n')
		id = strings.TrimSpace(id)
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)
		email, _ := reader.ReadString('\n')
		email = strings.TrimSpace(email)

		// New user and add it to your slice
		newUser := user.NewUser(id, name, email)
		users = append(users, newUser)
	}

	// Each book's string representation
	for _, book := range books {
		fmt.Println(book.String())
	}

	// Each user's string representation
	for _, user := range users {
		fmt.Println(user.String())
	}
}
