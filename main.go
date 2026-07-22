package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	b "github.com/thebigyovadiaz/library-management/src/book"
	l "github.com/thebigyovadiaz/library-management/src/library"
	u "github.com/thebigyovadiaz/library-management/src/user"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Create a new library
	library := l.NewLibrary()

	// Read number of books
	numBooksStr, _ := reader.ReadString('\n')
	numBooks, _ := strconv.Atoi(strings.TrimSpace(numBooksStr))

	// Read each book's details
	for range numBooks {
		id, _ := reader.ReadString('\n')
		id = strings.TrimSpace(id)
		title, _ := reader.ReadString('\n')
		title = strings.TrimSpace(title)
		author, _ := reader.ReadString('\n')
		author = strings.TrimSpace(author)
		isbn, _ := reader.ReadString('\n')
		isbn = strings.TrimSpace(isbn)

		book := b.NewBook(id, title, author, isbn)
		library.AddBook(book)
	}

	// Read number of users
	numUsersStr, _ := reader.ReadString('\n')
	numUsers, _ := strconv.Atoi(strings.TrimSpace(numUsersStr))

	for range numUsers {
		id, _ := reader.ReadString('\n')
		id = strings.TrimSpace(id)

		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		email, _ := reader.ReadString('\n')
		email = strings.TrimSpace(email)

		user := u.NewUser(id, name, email)
		library.AddUser(user)
	}

	// Convert library to JSON and print it
	fmt.Println(library.ToJSON())

	// Read number of searches
	/*numSearchesStr, _ := reader.ReadString('\n')
	numSearches, _ := strconv.Atoi(strings.TrimSpace(numSearchesStr))

	// Process each search
	for range numSearches {
		searchType, _ := reader.ReadString('\n')
		searchType = strings.TrimSpace(searchType)
		query, _ := reader.ReadString('\n')
		query = strings.TrimSpace(query)

		// Search strategy based on searchType
		var strategy s.Strategy

		// Implement strategy selection
		switch searchType {
		case "title":
			strategy = s.TitleSearch{}
		case "author":
			strategy = s.AuthorSearch{}
		case "isbn":
			strategy = s.ISBNSearch{}
		}

		results := library.Search(strategy, query)
		fmt.Printf("Search by %s: %s\n", searchType, query)

		if len(results) == 0 {
			fmt.Println("No results")
		} else {
			var ids []string
			for _, book := range results {
				ids = append(ids, book.ID)
			}
			fmt.Println(strings.Join(ids, ","))
		}
	}*/
}
