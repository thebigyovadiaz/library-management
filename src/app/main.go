package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/thebigyovadiaz/library-management/src/app/cli"
	l "github.com/thebigyovadiaz/library-management/src/business/library"
)

func main() {
	var n int
	fmt.Scanln(&n)

	scanner := bufio.NewScanner(os.Stdin)

	library := l.NewLibrary()
	cli := cli.NewCLI(library)

	for i := 0; i < n; i++ {
		scanner.Scan()
		command := scanner.Text()
		result := cli.Run(command)
		fmt.Println(result)
	}
}
