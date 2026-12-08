// Command cli is the entry point of the dotfiles installer.
// Build it with: go build -o dotfiles ./cmd/cli
package main

import (
	"os"

	"dotfiles/internal/app"
)

func main() {
	a := app.New(os.Stdin, os.Stdout, os.Stderr)
	os.Exit(a.Run(os.Args[1:]))
}
