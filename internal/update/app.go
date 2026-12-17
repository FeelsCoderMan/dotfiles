package update

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"dotfiles/internal/constants"
	"dotfiles/internal/printer"
	"dotfiles/internal/system"
)

// App is the software-update program. A systemd timer starts it, so it
// reports through desktop notifications: nobody watches its terminal.
type App struct {
	sys    system.System
	stdout io.Writer
	stderr io.Writer
}

// New returns an App that runs commands through sys.
func New(sys system.System, stdout, stderr io.Writer) *App {
	return &App{sys: sys, stdout: stdout, stderr: stderr}
}

// Run runs the program with the given arguments (without the program name)
// and returns its exit code.
func (a *App) Run(args []string) int {
	// systemd stops the service with SIGTERM, at logout for example.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return a.run(ctx, args)
}

func (a *App) run(ctx context.Context, args []string) int {
	if len(args) == 1 && (args[0] == constants.OptHelpShort || args[0] == constants.OptHelp) {
		return a.help(a.stdout, constants.ExitOK)
	}

	if len(args) > 0 {
		errOut := printer.New(a.stderr)
		errOut.Printf(constants.ErrArgumentFmt, constants.SoftwareUpdateName, args[0])

		return a.help(a.stderr, constants.ExitUsage)
	}

	u := Updater{
		Sys: a.sys,
		Installing: func(r Result) {
			a.notify(ctx, constants.UrgencyLow, constants.UpdateTitleInstalling, summary(r))
		},
	}

	r, err := u.Update(ctx)
	if err != nil {
		errOut := printer.New(a.stderr)
		errOut.Printf(constants.ErrLineFmt, constants.SoftwareUpdateName, err)
		a.notify(ctx, constants.UrgencyCritical, constants.UpdateTitleFailed, fmt.Sprintf(constants.UpdateBodyFailedFmt, err))

		return constants.ExitFailure
	}

	if !r.Updated() {
		return constants.ExitOK
	}

	body := fmt.Sprintf(constants.UpdateBodyDoneFmt, summary(r))

	if r.Restart {
		body += constants.UpdateBodyRestart
	}

	a.notify(ctx, constants.UrgencyNormal, constants.UpdateTitleDone, body)

	return constants.ExitOK
}

// summary says how many packages and apps a run updates.
func summary(r Result) string {
	packages := fmt.Sprintf(constants.UpdatePackagesFmt, r.Packages)
	apps := fmt.Sprintf(constants.UpdateAppsFmt, r.Apps)

	switch {
	case r.Packages > 0 && r.Apps > 0:
		return fmt.Sprintf(constants.UpdateBodyCountFmt, packages, apps)
	case r.Apps > 0:
		return apps
	default:
		return packages
	}
}

// notify shows a notification. If that fails, the error goes to stderr,
// which systemd keeps in the journal.
func (a *App) notify(ctx context.Context, urgency, title, body string) {
	args := system.Args(constants.ArgsNotifyApp, constants.UpdateAppName)
	args = append(args, constants.ArgsNotifyIcon, constants.UpdateIcon, constants.ArgsNotifyUrgency, urgency, title, body)

	if _, err := a.sys.Output(ctx, constants.CmdNotifySend, args...); err != nil {
		errOut := printer.New(a.stderr)
		errOut.Printf(constants.ErrUpdateNotifyFmt, constants.SoftwareUpdateName, err)
	}
}

func (a *App) help(w io.Writer, code int) int {
	out := printer.New(w)
	out.Printf(constants.UpdateHelpUsageFmt, constants.SoftwareUpdateName)
	out.Println(constants.UpdateHelpIntro)
	out.Println(constants.HelpOptions)
	out.Println(constants.UpdateHelpOpt)

	if out.Err() != nil && code == constants.ExitOK {
		return constants.ExitFailure
	}

	return code
}
