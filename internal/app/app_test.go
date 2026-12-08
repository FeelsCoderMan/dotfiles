package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"dotfiles/internal/constants"
	"dotfiles/internal/steps"
)

// runCLI runs the program with args and returns its exit code and output.
// The environment is never built: these tests stop before any check runs,
// and fail if one would.
func runCLI(args []string) (code int, stdout, stderr string) {
	var out, errOut strings.Builder

	a := &App{
		stdin:  strings.NewReader(""),
		stdout: &out,
		stderr: &errOut,
		newEnv: noEnv,
	}

	code = a.run(context.Background(), args)

	return code, out.String(), errOut.String()
}

func noEnv(string) (steps.Env, error) {
	return steps.Env{}, errors.New("test reached the environment")
}

// usageLine is what stderr shows for a usage error with message msg.
func usageLine(msg string) string {
	return fmt.Sprintf(constants.ErrUsageLineFmt, constants.ProgramName, msg, constants.ProgramName)
}

// commandUsage is the first part of a command's help.
func commandUsage(name, details string) string {
	return fmt.Sprintf(constants.HelpCmdUsageFmt, constants.ProgramName, name, details)
}

func TestRun(t *testing.T) {
	mainUsage := fmt.Sprintf(constants.HelpUsageFmt, constants.ProgramName)
	installUsage := commandUsage(constants.CmdNameInstall, constants.DetailsInstall)

	tests := map[string]struct {
		args          []string
		wantCode      int
		wantStdout    []string // text stdout must contain
		wantNotStdout []string // text stdout must not contain
		wantStderr    string
	}{
		"no arguments shows help": {
			wantStdout: []string{mainUsage, constants.HelpCommands, constants.StepPackages},
		},
		"-h shows help": {
			args:       []string{constants.OptHelpShort},
			wantStdout: []string{mainUsage, constants.HelpCommands},
		},
		"--help shows help": {
			args:       []string{constants.OptHelp},
			wantStdout: []string{mainUsage, constants.HelpCommands},
		},
		"help shows help": {
			args:       []string{constants.CmdNameHelp},
			wantStdout: []string{mainUsage, constants.HelpCommands},
		},
		"install -h shows install help": {
			args:       []string{constants.CmdNameInstall, constants.OptHelpShort},
			wantStdout: []string{installUsage, constants.HelpYesOpt},
		},
		"install --help shows install help": {
			args:       []string{constants.CmdNameInstall, constants.OptHelp},
			wantStdout: []string{installUsage, constants.HelpYesOpt},
		},
		"help install shows install help": {
			args:       []string{constants.CmdNameHelp, constants.CmdNameInstall},
			wantStdout: []string{installUsage, constants.HelpYesOpt},
		},
		"--help after a step still shows help": {
			args:       []string{constants.CmdNameInstall, constants.StepShell, constants.OptHelp},
			wantStdout: []string{installUsage},
		},
		"check help leaves out --yes": {
			args:          []string{constants.CmdNameCheck, constants.OptHelp},
			wantStdout:    []string{commandUsage(constants.CmdNameCheck, constants.DetailsCheck)},
			wantNotStdout: []string{constants.HelpYesOpt},
		},
		"unknown command": {
			args:       []string{"frobnicate"},
			wantCode:   constants.ExitUsage,
			wantStderr: usageLine(fmt.Sprintf(constants.ErrUnknownCmdFmt, "frobnicate")),
		},
		"unknown option before the command": {
			args:       []string{"--bogus"},
			wantCode:   constants.ExitUsage,
			wantStderr: usageLine(fmt.Sprintf(constants.ErrUnknownOptFmt, "--bogus")),
		},
		"unknown step": {
			args:       []string{constants.CmdNameInstall, "nosuchstep"},
			wantCode:   constants.ExitUsage,
			wantStderr: usageLine(fmt.Sprintf(constants.ErrUnknownStepFmt, "nosuchstep")),
		},
		"--yes only belongs to install": {
			args:       []string{constants.CmdNameCheck, constants.OptionPrefix + constants.OptionPrefix + constants.FlagYes},
			wantCode:   constants.ExitUsage,
			wantStderr: usageLine(fmt.Sprintf(constants.ErrBadFlagFmt, constants.CmdNameCheck, constants.OptionPrefix+constants.FlagYes)),
		},
		"unknown option after the command": {
			args:       []string{constants.CmdNameInstall, "--colour"},
			wantCode:   constants.ExitUsage,
			wantStderr: usageLine(fmt.Sprintf(constants.ErrBadFlagFmt, constants.CmdNameInstall, "-colour")),
		},
		"help for an unknown command": {
			args:       []string{constants.CmdNameHelp, "frobnicate"},
			wantCode:   constants.ExitUsage,
			wantStderr: usageLine(fmt.Sprintf(constants.ErrUnknownCmdFmt, "frobnicate")),
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := runCLI(tc.args)

			if code != tc.wantCode {
				t.Errorf("exit code: expected: %#v, got: %#v", tc.wantCode, code)
			}

			for _, want := range tc.wantStdout {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout: expected it to contain %#v, got: %#v", want, stdout)
				}
			}

			for _, unwanted := range tc.wantNotStdout {
				if strings.Contains(stdout, unwanted) {
					t.Errorf("stdout: expected it not to contain %#v, got: %#v", unwanted, stdout)
				}
			}

			if stderr != tc.wantStderr {
				t.Errorf("stderr: expected: %#v, got: %#v", tc.wantStderr, stderr)
			}
		})
	}
}

func TestParse(t *testing.T) {
	install, _ := findCommand(constants.CmdNameInstall)
	shellAndDotfiles := []string{constants.StepShell, constants.StepDotfiles}
	yes := constants.OptionPrefix + constants.OptionPrefix + constants.FlagYes
	yesShort := constants.OptionPrefix + constants.FlagYesShort
	repoShort := constants.OptionPrefix + constants.FlagRepoShort

	tests := map[string]struct {
		args    []string
		want    options
		wantErr bool
	}{
		"flag before the steps": {
			args: []string{yes, constants.StepShell, constants.StepDotfiles},
			want: options{yes: true, steps: shellAndDotfiles},
		},
		"flag between the steps": {
			args: []string{constants.StepShell, yes, constants.StepDotfiles},
			want: options{yes: true, steps: shellAndDotfiles},
		},
		"short flag after the steps": {
			args: []string{constants.StepShell, constants.StepDotfiles, yesShort},
			want: options{yes: true, steps: shellAndDotfiles},
		},
		"steps after end of options": {
			args: []string{yesShort, constants.EndOfOptions, constants.StepShell, constants.StepDotfiles},
			want: options{yes: true, steps: shellAndDotfiles},
		},
		"repo with a value": {
			args: []string{repoShort, "/tmp/x", constants.StepPackages},
			want: options{repo: "/tmp/x", steps: []string{constants.StepPackages}},
		},
		"unknown step": {
			args:    []string{"nosuchstep"},
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := parse(install, tc.args)

			if (err != nil) != tc.wantErr {
				t.Fatalf("error: expected one: %#v, got: %#v", tc.wantErr, err)
			}

			if tc.wantErr {
				return
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("expected: %#v, got: %#v", tc.want, got)
			}
		})
	}
}
