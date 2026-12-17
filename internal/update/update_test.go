package update

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"dotfiles/internal/constants"
	"dotfiles/internal/system"
	"dotfiles/internal/system/systemtest"
)

const twoPackages = "Getting updates\n" +
	"Status:\tQuerying\n" +
	"Security     tuned-2.29.0-1.fc44.noarch (updates)\n" +
	"Enhancement  vim-enhanced-2:9.2.1514-1.fc44.x86_64 (updates)\n"

const oneApp = "com.google.Chrome\n"

var (
	refresh      = line(constants.CmdPkcon, constants.ArgsPkconRefresh...)
	getUpdates   = line(constants.CmdPkcon, constants.ArgsPkconGetUpdates...)
	pkconUpdate  = line(constants.CmdPkcon, constants.ArgsPkconUpdate...)
	listFlatpaks = line(constants.CmdFlatpak, constants.ArgsFlatpakUpdates...)
	flatpakApply = line(constants.CmdFlatpak, constants.ArgsFlatpakUpdate...)
	restartCheck = line(constants.CmdDNF, constants.ArgsNeedsRestarting...)
)

// codedErr is a command that exited with the given code.
type codedErr int

func (c codedErr) Error() string {
	return fmt.Sprintf("exit status %d", int(c))
}

func (c codedErr) ExitCode() int {
	return int(c)
}

func line(name string, args ...string) string {
	return strings.Join(append([]string{name}, args...), " ")
}

func notification(urgency, title, body string) string {
	args := system.Args(constants.ArgsNotifyApp, constants.UpdateAppName)
	args = append(args, constants.ArgsNotifyIcon, constants.UpdateIcon, constants.ArgsNotifyUrgency, urgency, title, body)

	return line(constants.CmdNotifySend, args...)
}

// recorder wraps the fake to record the notifications, in order.
type recorder struct {
	*systemtest.Fake
	notified []string
}

func (r *recorder) Output(ctx context.Context, name string, args ...string) (string, error) {
	if name == constants.CmdNotifySend {
		r.notified = append(r.notified, line(name, args...))
		return "", nil
	}

	return r.Fake.Output(ctx, name, args...)
}

func TestRun(t *testing.T) {
	packagesAndApp := "2 system package(s) and 1 Flatpak app(s)"
	failure := fmt.Errorf(constants.ErrCommandFmt, constants.CmdPkcon, "update", codedErr(1))

	tests := map[string]struct {
		packages     string // pkcon get-updates output; "" means none
		apps         string // flatpak remote-ls output
		noFlatpak    bool
		restart      bool
		runErr       map[string]error
		wantRan      []string
		wantNotified []string
		wantCode     int
	}{
		"nothing to update": {
			wantRan: []string{refresh},
		},
		"packages and an app": {
			packages: twoPackages,
			apps:     oneApp,
			wantRan:  []string{refresh, pkconUpdate, flatpakApply},
			wantNotified: []string{
				notification(constants.UrgencyLow, constants.UpdateTitleInstalling, packagesAndApp),
				notification(constants.UrgencyNormal, constants.UpdateTitleDone, packagesAndApp+" updated."),
			},
		},
		"only an app, without restart": {
			apps:    oneApp,
			wantRan: []string{refresh, flatpakApply},
			wantNotified: []string{
				notification(constants.UrgencyLow, constants.UpdateTitleInstalling, "1 Flatpak app(s)"),
				notification(constants.UrgencyNormal, constants.UpdateTitleDone, "1 Flatpak app(s) updated."),
			},
		},
		"packages needing a restart, no Flatpak": {
			packages:  twoPackages,
			noFlatpak: true,
			restart:   true,
			wantRan:   []string{refresh, pkconUpdate},
			wantNotified: []string{
				notification(constants.UrgencyLow, constants.UpdateTitleInstalling, "2 system package(s)"),
				notification(constants.UrgencyNormal, constants.UpdateTitleDone, "2 system package(s) updated."+constants.UpdateBodyRestart),
			},
		},
		"pkcon has nothing to refresh": {
			runErr:  map[string]error{refresh: codedErr(constants.PkconNothingToDo)},
			wantRan: []string{refresh},
		},
		"the update fails": {
			packages: twoPackages,
			runErr:   map[string]error{pkconUpdate: failure},
			wantRan:  []string{refresh, pkconUpdate},
			wantNotified: []string{
				notification(constants.UrgencyLow, constants.UpdateTitleInstalling, "2 system package(s)"),
				notification(constants.UrgencyCritical, constants.UpdateTitleFailed,
					fmt.Sprintf(constants.UpdateBodyFailedFmt, fmt.Errorf(constants.ErrUpdateFmt, failure))),
			},
			wantCode: constants.ExitFailure,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			fake := &systemtest.Fake{
				Outputs: map[string]string{
					getUpdates:   tc.packages,
					listFlatpaks: tc.apps,
				},
				Paths:  map[string]string{constants.CmdFlatpak: "/usr/bin/flatpak"},
				RunErr: tc.runErr,
			}

			if tc.noFlatpak {
				fake.Paths = nil
			}

			// A missing entry makes the fake exit 1: "restart needed".
			if !tc.restart {
				fake.Outputs[restartCheck] = ""
			}

			sys := &recorder{Fake: fake}
			var stderr bytes.Buffer

			code := New(sys, &bytes.Buffer{}, &stderr).run(context.Background(), nil)

			if code != tc.wantCode {
				t.Errorf("exit code: expected: %#v, got: %#v (stderr: %s)", tc.wantCode, code, stderr.String())
			}

			if !slices.Equal(fake.Ran, tc.wantRan) {
				t.Errorf("ran: expected: %#v, got: %#v", tc.wantRan, fake.Ran)
			}

			if !slices.Equal(sys.notified, tc.wantNotified) {
				t.Errorf("notified: expected: %#v, got: %#v", tc.wantNotified, sys.notified)
			}
		})
	}
}

func TestListFailureStopsBeforeInstalling(t *testing.T) {
	fake := &systemtest.Fake{} // get-updates isn't set up, so it fails
	u := Updater{Sys: fake}

	_, err := u.Update(context.Background())

	var coded systemtest.ExitError

	if !errors.As(err, &coded) {
		t.Fatalf("expected the get-updates failure, got: %v", err)
	}

	if !slices.Equal(fake.Ran, []string{refresh}) {
		t.Errorf("ran: expected only the refresh, got: %#v", fake.Ran)
	}
}

func TestCountPackages(t *testing.T) {
	tests := map[string]struct {
		out  string
		want int
	}{
		"package lines":     {out: twoPackages, want: 2},
		"no updates":        {out: "Getting updates\nStatus:\tFinished\n", want: 0},
		"empty":             {out: "", want: 0},
		"no repo in parens": {out: "Security tuned-2.29.0-1.fc44.noarch updates\n", want: 0},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := countPackages(tc.out); got != tc.want {
				t.Errorf("expected: %#v, got: %#v", tc.want, got)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	var stdout bytes.Buffer

	code := New(&systemtest.Fake{}, &stdout, &bytes.Buffer{}).run(context.Background(), []string{constants.OptHelp})

	if code != constants.ExitOK || !strings.Contains(stdout.String(), constants.SoftwareUpdateName) {
		t.Errorf("expected help on stdout and exit 0, got %d: %q", code, stdout.String())
	}
}
