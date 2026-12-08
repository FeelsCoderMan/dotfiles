// Command display-mode is the Super+P screen switcher for niri.
// The dotfiles installer builds it into ~/.local/bin/display-mode.
package main

import (
	"os"

	"dotfiles/internal/display"
	"dotfiles/internal/system"
)

func main() {
	a := display.New(system.NewExec(), os.Stdout, os.Stderr)
	os.Exit(a.Run(os.Args[1:]))
}
