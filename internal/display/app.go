package display

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"

	"dotfiles/internal/constants"
	"dotfiles/internal/printer"
	"dotfiles/internal/system"
)

// App is the display-mode program. It's started from a key binding, so it
// also shows errors as a desktop notification: there is no terminal to
// read them in.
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	return a.run(ctx, args)
}

func (a *App) run(ctx context.Context, args []string) int {
	if len(args) == 1 && (args[0] == constants.OptHelpShort || args[0] == constants.OptHelp) {
		return a.help(a.stdout, constants.ExitOK)
	}

	if len(args) > 0 {
		errOut := printer.New(a.stderr)
		errOut.Printf(constants.ErrArgumentFmt, constants.DisplayModeName, args[0])

		return a.help(a.stderr, constants.ExitUsage)
	}

	err := Switcher{Sys: a.sys}.Switch(ctx)
	if err == nil {
		return constants.ExitOK
	}

	// If stderr fails too, the notification is the last way to tell the user.
	errOut := printer.New(a.stderr)
	errOut.Printf(constants.ErrLineFmt, constants.DisplayModeName, err)

	notify := system.Args(constants.ArgsNotifyApp, constants.NotifyAppName, constants.NotifyTitle, err.Error())

	if _, notifyErr := a.sys.Output(ctx, constants.CmdNotifySend, notify...); notifyErr != nil {
		errOut.Printf(constants.ErrNotifyFmt, constants.DisplayModeName, notifyErr)
	}

	return constants.ExitFailure
}

func (a *App) help(w io.Writer, code int) int {
	out := printer.New(w)
	out.Printf(constants.DisplayHelpUsageFmt, constants.DisplayModeName)
	out.Println(constants.DisplayHelpIntro)
	out.Printf(constants.DisplayHelpEntryFmt, constants.ChoiceExtend, constants.DisplayHelpExtend)
	out.Printf(constants.DisplayHelpEntryFmt, constants.ChoiceMirror, constants.DisplayHelpMirror)
	out.Printf(constants.DisplayHelpEntryFmt, constants.ChoiceLaptopOnly, constants.DisplayHelpLaptop)
	out.Printf(constants.DisplayHelpEntryFmt, constants.ChoiceExternalOnly, constants.DisplayHelpExternal)
	out.Printf(constants.DisplayHelpEntryFmt, constants.ChoiceSettings, fmt.Sprintf(constants.DisplayHelpSettingsFmt, constants.CmdSettings))
	out.Println(constants.DisplayHelpOutro)
	out.Println(constants.HelpOptions)
	out.Println(constants.DisplayHelpOpt)

	if out.Err() != nil && code == constants.ExitOK {
		return constants.ExitFailure
	}

	return code
}
