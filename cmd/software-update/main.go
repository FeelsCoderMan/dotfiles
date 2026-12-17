// Command software-update installs system and Flatpak updates in the
// background and tells the user with a notification when it's done.
// The dotfiles installer builds it into ~/.local/bin/software-update, and a
// systemd user timer runs it.
package main

import (
	"os"

	"dotfiles/internal/system"
	"dotfiles/internal/update"
)

func main() {
	a := update.New(system.NewExec(), os.Stdout, os.Stderr)
	os.Exit(a.Run(os.Args[1:]))
}
