// Package app is the command-line interface: it parses the arguments, runs
// the installer and turns the result into output and an exit code.
package app

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"os/user"
	"path/filepath"
	"slices"
	"strings"

	"dotfiles/internal/constants"
	"dotfiles/internal/installer"
	"dotfiles/internal/printer"
	"dotfiles/internal/steps"
	"dotfiles/internal/system"
)

// command is one subcommand: check, plan or install.
type command struct {
	name    string
	summary string
	details string
	install bool // asks for permission, then installs
	plan    bool // shows the plan
}

var commands = []command{
	{
		name:    constants.CmdNameCheck,
		summary: constants.SummaryCheck,
		details: constants.DetailsCheck,
	},
	{
		name:    constants.CmdNamePlan,
		summary: constants.SummaryPlan,
		details: constants.DetailsPlan,
		plan:    true,
	},
	{
		name:    constants.CmdNameInstall,
		summary: constants.SummaryInstall,
		details: constants.DetailsInstall,
		plan:    true,
		install: true,
	},
}

func findCommand(name string) (command, bool) {
	for _, cmd := range commands {
		if cmd.name == name {
			return cmd, true
		}
	}

	return command{}, false
}

// usageError is a mistake in the command line. It exits with ExitUsage.
type usageError struct {
	msg string
}

func (e usageError) Error() string {
	return e.msg
}

func usagef(format string, a ...any) error {
	return usageError{fmt.Sprintf(format, a...)}
}

// errCancelled means the user answered no; nothing was changed.
var errCancelled = errors.New(constants.ErrCancelled)

// App is the program. Make one with New and start it with Run.
type App struct {
	stdin       io.Reader
	stdout      io.Writer
	stderr      io.Writer
	interactive bool // stdin is a terminal, so the user can be asked
	newEnv      func(repo string) (steps.Env, error)
}

// New returns an App that reads from stdin and writes to stdout and stderr.
func New(stdin *os.File, stdout, stderr io.Writer) *App {
	return &App{
		stdin:       stdin,
		stdout:      stdout,
		stderr:      stderr,
		interactive: isTerminal(stdin),
		newEnv:      realEnv,
	}
}

// Run runs the program with the given arguments (without the program name)
// and returns its exit code. Ctrl+C cancels whatever is running.
func (a *App) Run(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	return a.run(ctx, args)
}

func (a *App) run(ctx context.Context, args []string) int {
	err := a.dispatch(ctx, args)
	var uerr usageError

	// If writing to stderr fails too, there is nowhere left to report it;
	// the exit code still tells the caller the run failed.
	errOut := printer.New(a.stderr)

	switch {
	case err == nil:
		return constants.ExitOK
	case errors.As(err, &uerr):
		errOut.Printf(constants.ErrUsageLineFmt, constants.ProgramName, err, constants.ProgramName)
		return constants.ExitUsage
	default:
		errOut.Printf(constants.ErrLineFmt, constants.ProgramName, err)
		return constants.ExitFailure
	}
}

func (a *App) dispatch(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return a.mainHelp(a.stdout)
	}

	switch args[0] {
	case constants.OptHelpShort, constants.OptHelp:
		return a.mainHelp(a.stdout)
	case constants.CmdNameHelp:
		if len(args) == 1 {
			return a.mainHelp(a.stdout)
		}

		cmd, ok := findCommand(args[1])
		if !ok {
			return usagef(constants.ErrUnknownCmdFmt, args[1])
		}

		return a.commandHelp(a.stdout, cmd)
	}

	if strings.HasPrefix(args[0], constants.OptionPrefix) {
		return usagef(constants.ErrUnknownOptFmt, args[0])
	}

	cmd, ok := findCommand(args[0])
	if !ok {
		return usagef(constants.ErrUnknownCmdFmt, args[0])
	}

	return a.runCommand(ctx, cmd, args[1:])
}

// options are the parsed flags and step names of one command.
type options struct {
	yes   bool
	repo  string
	steps []string
	help  bool
}

// parse reads flags and step names in any order, like most CLIs:
// "install shell --yes" and "install --yes shell" mean the same.
func parse(cmd command, args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	// Usage texts are empty: help comes from commandHelp instead.
	fs.StringVar(&o.repo, constants.FlagRepo, "", "")
	fs.StringVar(&o.repo, constants.FlagRepoShort, "", "")
	fs.BoolVar(&o.help, constants.FlagHelp, false, "")
	fs.BoolVar(&o.help, constants.FlagHelpShort, false, "")

	if cmd.install {
		fs.BoolVar(&o.yes, constants.FlagYes, false, "")
		fs.BoolVar(&o.yes, constants.FlagYesShort, false, "")
	}

	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				o.help = true
				return o, nil
			}

			return o, usagef(constants.ErrBadFlagFmt, cmd.name, strings.TrimPrefix(err.Error(), constants.FlagErrorPrefix))
		}

		args = fs.Args()
		if len(args) == 0 {
			break
		}

		if args[0] == constants.EndOfOptions {
			o.steps = append(o.steps, args[1:]...)
			break
		}

		o.steps = append(o.steps, args[0])
		args = args[1:]
	}

	for _, s := range o.steps {
		isStep := func(i constants.StepInfo) bool {
			return i.Name == s
		}

		if !slices.ContainsFunc(constants.Steps, isStep) {
			return o, usagef(constants.ErrUnknownStepFmt, s)
		}
	}

	return o, nil
}

func (a *App) runCommand(ctx context.Context, cmd command, args []string) error {
	o, err := parse(cmd, args)
	if err != nil {
		return err
	}

	if o.help {
		return a.commandHelp(a.stdout, cmd)
	}

	env, err := a.newEnv(o.repo)
	if err != nil {
		return err
	}

	in := installer.New(append([]installer.Step{steps.Preflight{Env: env, UID: os.Getuid()}}, selectSteps(env, o.steps)...)...)

	out := printer.New(a.stdout)
	out.Println(constants.OutChecking)
	report := in.Check(ctx)

	for _, w := range report.Warnings {
		out.Printf(constants.OutWarningFmt, w)
	}

	if !report.OK() {
		out.Printf(constants.OutProblemsFmt, len(report.Errors))

		for _, e := range report.Errors {
			out.Printf(constants.OutProblemFmt, e)
		}

		return errors.Join(errors.New(constants.ErrChecksFailed), out.Err())
	}

	out.Println(constants.OutChecksPassed)

	if !cmd.plan {
		return out.Err()
	}

	plan, err := in.Plan(ctx)
	if err != nil {
		return err
	}

	out.Println(constants.OutPlan)

	if err := out.Err(); err != nil {
		return err
	}

	if err := plan.Render(a.stdout); err != nil {
		return err
	}

	if plan.Pending() == 0 {
		out.Println(constants.OutNothingToDo)
		return out.Err()
	}

	if !cmd.install {
		return out.Err()
	}

	if !o.yes {
		if err := a.confirm(); err != nil {
			return err
		}
	}

	if err := in.Apply(ctx, plan, a.stdout); err != nil {
		return err
	}

	out.Println(constants.OutFinished)

	return out.Err()
}

// selectSteps returns the named steps in their normal order; all of them
// when none are named.
func selectSteps(env steps.Env, names []string) []installer.Step {
	all := []installer.Step{
		steps.Packages{Env: env},
		steps.Shell{Env: env},
		steps.Dotfiles{Env: env},
		steps.SystemFiles{Env: env},
	}

	if len(names) == 0 {
		return all
	}

	var out []installer.Step

	for _, s := range all {
		if slices.Contains(names, s.Name()) {
			out = append(out, s)
		}
	}

	return out
}

// confirm asks the user to approve the plan. Only y or yes approves.
func (a *App) confirm() error {
	if !a.interactive {
		return errors.New(constants.ErrNoTerminal)
	}

	out := printer.New(a.stdout)
	out.Printf(constants.OutConfirm)

	if err := out.Err(); err != nil {
		return err
	}

	// io.EOF means the input ended without a newline: use what was typed.
	answer, err := bufio.NewReader(a.stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf(constants.ErrReadAnswerFmt, err)
	}

	if slices.Contains(constants.YesAnswers, strings.ToLower(strings.TrimSpace(answer))) {
		return nil
	}

	return errCancelled
}

// realEnv describes this machine. The repo is --repo if given, otherwise the
// current folder, otherwise the folder the executable is in.
func realEnv(repo string) (steps.Env, error) {
	repo, err := findRepo(repo)
	if err != nil {
		return steps.Env{}, err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return steps.Env{}, err
	}

	u, err := user.Current()
	if err != nil {
		return steps.Env{}, err
	}

	return steps.Env{Home: home, User: u.Username, Repo: repo, Sys: system.NewExec()}, nil
}

func findRepo(flagValue string) (string, error) {
	isRepo := func(dir string) bool {
		_, err := os.Stat(filepath.Join(dir, constants.RepoMarker))
		return err == nil
	}

	if flagValue != "" {
		abs, err := filepath.Abs(flagValue)
		if err != nil {
			return "", err
		}

		if !isRepo(abs) {
			return "", usagef(constants.ErrNotRepoFmt, flagValue, constants.RepoMarker)
		}

		return abs, nil
	}

	if wd, err := os.Getwd(); err == nil && isRepo(wd) {
		return wd, nil
	}

	if exe, err := os.Executable(); err == nil {
		if dir := filepath.Dir(exe); isRepo(dir) {
			return dir, nil
		}
	}

	return "", usagef(constants.ErrNoRepo)
}

func (a *App) mainHelp(w io.Writer) error {
	p := constants.ProgramName
	out := printer.New(w)
	out.Printf(constants.HelpIntroFmt, p)
	out.Printf(constants.HelpUsageFmt, p)
	out.Println(constants.HelpCommands)

	for _, cmd := range commands {
		out.Printf(constants.HelpEntryFmt, cmd.name, cmd.summary)
	}

	out.Printf(constants.HelpEntryFmt, constants.CmdNameHelp, constants.SummaryHelp)
	out.Println()
	writeSteps(out)
	out.Println(constants.HelpOptions)
	out.Println(constants.HelpMainHelpOpt)
	out.Printf(constants.HelpMoreFmt, p)

	return out.Err()
}

func (a *App) commandHelp(w io.Writer, cmd command) error {
	p := constants.ProgramName
	out := printer.New(w)
	out.Printf(constants.HelpCmdUsageFmt, p, cmd.name, cmd.details)
	writeSteps(out)
	out.Println(constants.HelpOptions)

	if cmd.install {
		out.Println(constants.HelpYesOpt)
	}

	out.Println(constants.HelpRepoOpt)
	out.Println(constants.HelpRepoOptMore)
	out.Println(constants.HelpCmdHelpOpt)
	out.Printf(constants.HelpExamplesFmt, p, cmd.name, p, cmd.name, constants.StepShell, constants.StepDotfiles)
	out.Printf(constants.HelpExitStatusFmt, constants.ExitOK, constants.ExitFailure, constants.ExitUsage)

	return out.Err()
}

func writeSteps(out *printer.Printer) {
	out.Println(constants.HelpSteps)

	for _, s := range constants.Steps {
		out.Printf(constants.HelpEntryFmt, s.Name, s.Summary)
	}
}
