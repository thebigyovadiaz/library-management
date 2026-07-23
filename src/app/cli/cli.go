package cli

import (
	"strings"

	"github.com/thebigyovadiaz/library-management/src/business/cmd"
	l "github.com/thebigyovadiaz/library-management/src/business/library"
)

// CLI handles command-line interface operations
type CLI struct {
	library  *l.Library
	commands map[string]cmd.Command
}

// NewCLI creates a new CLI instance with registered commands
func NewCLI(lib *l.Library) *CLI {
	cli := &CLI{
		library:  lib,
		commands: make(map[string]cmd.Command),
	}
	cli.commands["addbook"] = &cmd.AddBookCommand{}
	cli.commands["adduser"] = &cmd.AddUserCommand{}
	cli.commands["borrow"] = &cmd.BorrowCommand{}
	cli.commands["return"] = &cmd.ReturnCommand{}
	cli.commands["listbooks"] = &cmd.ListBooksCommand{}
	return cli
}

// Run parses and executes a command string
func (c *CLI) Run(input string) string {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return "No command provided"
	}
	cmd, exists := c.commands[parts[0]]
	if !exists {
		return "Unknown command: " + parts[0]
	}
	return cmd.Execute(c.library, parts[1:])
}
