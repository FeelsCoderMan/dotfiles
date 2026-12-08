// Package steps holds the setup steps: preflight, packages, shell, dotfiles
// and system. Every name, path and message they use is in the constants
// package.
package steps

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"os"
	"strings"

	"dotfiles/internal/constants"
	"dotfiles/internal/installer"
	"dotfiles/internal/system"
)

// Env is what every step needs to know about the machine.
type Env struct {
	Home string        // the user's home folder
	User string        // the user's login name
	Repo string        // root of this dotfiles repo
	Sys  system.System // commands and network
}

// readList reads a package list: one entry per line, constants.ListComment
// starts a comment.
func readList(path string) (out []string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer func() {
		err = errors.Join(err, f.Close())
	}()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if i := strings.Index(line, constants.ListComment); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}

		if line != "" {
			out = append(out, line)
		}
	}

	return out, sc.Err()
}

// checkURLs reports every URL that doesn't answer with HTTP 200.
func checkURLs(ctx context.Context, sys system.System, urls ...string) []installer.Problem {
	var ps []installer.Problem

	for _, u := range urls {
		code, err := sys.Status(ctx, u)

		switch {
		case err != nil:
			ps = append(ps, installer.Errorf(constants.MsgUnreachableFmt, u, err))
		case code != http.StatusOK:
			ps = append(ps, installer.Errorf(constants.MsgDownloadFmt, u, code))
		}
	}

	return ps
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// tilde shortens a path under home to ~/...
func tilde(home, path string) string {
	if rest, ok := strings.CutPrefix(path, home+constants.PathSeparator); ok {
		return constants.HomePrefix + rest
	}

	return path
}
