// Package update installs software updates through PackageKit and Flatpak,
// the way Plasma's unattended updates did, and reports the result as a
// desktop notification.
package update

import (
	"context"
	"fmt"
	"strings"

	"dotfiles/internal/constants"
	"dotfiles/internal/system"
)

// Result says what an update run changed.
type Result struct {
	Packages int  // system packages updated
	Apps     int  // Flatpak refs updated
	Restart  bool // the computer should be restarted
}

// Updated reports whether anything was updated.
func (r Result) Updated() bool {
	return r.Packages > 0 || r.Apps > 0
}

// Updater finds and installs updates. PackageKit and Flatpak ask polkit,
// which lets the user of the active session update without a password.
type Updater struct {
	Sys system.System
	// Installing is called once the updates are known, before they're
	// installed.
	Installing func(Result)
}

// Update installs every pending update.
func (u Updater) Update(ctx context.Context) (Result, error) {
	var r Result

	if err := u.pkcon(ctx, constants.ArgsPkconRefresh); err != nil {
		return r, fmt.Errorf(constants.ErrRefreshFmt, err)
	}

	out, err := u.Sys.Output(ctx, constants.CmdPkcon, constants.ArgsPkconGetUpdates...)
	if err != nil && !nothingToDo(err) {
		return r, fmt.Errorf(constants.ErrListUpdatesFmt, err)
	}

	r.Packages = countPackages(out)

	if _, err := u.Sys.LookPath(constants.CmdFlatpak); err == nil {
		out, err := u.Sys.Output(ctx, constants.CmdFlatpak, constants.ArgsFlatpakUpdates...)
		if err != nil {
			return r, fmt.Errorf(constants.ErrListFlatpaksFmt, err)
		}

		r.Apps = countLines(out)
	}

	if !r.Updated() {
		return r, nil
	}

	if u.Installing != nil {
		u.Installing(r)
	}

	if r.Packages > 0 {
		if err := u.pkcon(ctx, constants.ArgsPkconUpdate); err != nil {
			return r, fmt.Errorf(constants.ErrUpdateFmt, err)
		}
	}

	if r.Apps > 0 {
		if err := u.Sys.Run(ctx, constants.CmdFlatpak, constants.ArgsFlatpakUpdate...); err != nil {
			return r, fmt.Errorf(constants.ErrFlatpakFmt, err)
		}
	}

	r.Restart = u.needsRestart(ctx)

	return r, nil
}

// pkcon runs pkcon with its output in the journal, treating "nothing to
// do" as success.
func (u Updater) pkcon(ctx context.Context, args []string) error {
	err := u.Sys.Run(ctx, constants.CmdPkcon, args...)
	if err != nil && !nothingToDo(err) {
		return err
	}

	return nil
}

// needsRestart asks dnf whether core libraries or services changed. If dnf
// can't tell, no restart is suggested.
func (u Updater) needsRestart(ctx context.Context) bool {
	_, err := u.Sys.Output(ctx, constants.CmdDNF, constants.ArgsNeedsRestarting...)
	code, ok := system.ExitCode(err)

	return ok && code == constants.NeedsRestartExit
}

func nothingToDo(err error) bool {
	code, ok := system.ExitCode(err)

	return ok && code == constants.PkconNothingToDo
}

// countPackages counts the package lines of pkcon get-updates --plain:
// "<type> <name-version.arch> (<repo>)". Progress lines are skipped.
func countPackages(out string) int {
	n := 0

	for _, l := range strings.Split(out, constants.Newline) {
		f := strings.Fields(l)

		if len(f) != constants.PkgFields {
			continue
		}

		if strings.HasPrefix(f[2], constants.PkgIDOpen) && strings.HasSuffix(f[2], constants.PkgIDClose) {
			n++
		}
	}

	return n
}

func countLines(out string) int {
	n := 0

	for _, l := range strings.Split(out, constants.Newline) {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}

	return n
}
