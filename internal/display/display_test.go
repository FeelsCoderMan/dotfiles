package display

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"dotfiles/internal/constants"
	"dotfiles/internal/system"
	"dotfiles/internal/system/systemtest"
)

// Screen names in the fake niri setup: one laptop, one external screen.
const (
	laptop      = "eDP-1"
	external    = "HDMI-A-1"
	twoScreens  = `{"` + external + `": {}, "` + laptop + `": {}}`
	laptopAlone = `{"` + laptop + `": {}}`
)

var (
	listScreens = line(constants.CmdNiri, constants.ArgsNiriOutputs...)
	stopMirror  = line(constants.CmdPkill, system.Args(constants.ArgsPkillExact, constants.CmdMirror)...)
	allChoices  = []string{
		constants.ChoiceExtend,
		constants.ChoiceMirror,
		constants.ChoiceLaptopOnly,
		constants.ChoiceExternalOnly,
		constants.ChoiceSettings,
	}
)

// line joins a command and its arguments the way the fake records them.
func line(name string, args ...string) string {
	return strings.Join(append([]string{name}, args...), " ")
}

func menuLine(prompt string) string {
	return line(constants.CmdNoctalia, system.Args(constants.ArgsDmenu, prompt)...)
}

// menuInput is what the menu receives: one choice per line.
func menuInput(choices ...string) string {
	return strings.Join(choices, constants.MenuSeparator) + constants.MenuSeparator
}

func niriArgs(args ...string) []string {
	return system.Args(constants.ArgsNiriMsg, args...)
}

func screen(name, state string) string {
	return line(constants.CmdNiri, niriArgs(constants.ArgsNiriOutput, name, state)...)
}

func focus(name string) string {
	return line(constants.CmdNiri, niriArgs(system.Args(constants.ArgsNiriFocus, name)...)...)
}

// niriError is the error Switch returns when the niri command args fails.
func niriError(args ...string) string {
	failed := systemtest.ExitError{Line: line(constants.CmdNiri, niriArgs(args...)...)}

	return fmt.Errorf(constants.ErrNiriFmt, strings.Join(args, constants.Space), failed).Error()
}

func notifyLine(msg string) string {
	return line(constants.CmdNotifySend, system.Args(constants.ArgsNotifyApp, constants.NotifyAppName, constants.NotifyTitle, msg)...)
}

// desktop is the fake niri setup for one test.
type desktop struct {
	screens string // niri's screen list; "" means niri doesn't answer
	prompt  string // the menu shown
	choice  string // what the user picks; "" means the menu is closed
	failing string // a command line that fails
}

func (d desktop) fake() *systemtest.Fake {
	outputs := map[string]string{
		screen(laptop, constants.ArgsOn):    "",
		screen(laptop, constants.ArgsOff):   "",
		screen(external, constants.ArgsOn):  "",
		screen(external, constants.ArgsOff): "",
		focus(external):                     "",
	}

	if d.screens != "" {
		outputs[listScreens] = d.screens
	}

	if d.choice != "" {
		outputs[menuLine(d.prompt)] = d.choice + constants.MenuSeparator
	}

	delete(outputs, d.failing)

	return &systemtest.Fake{Outputs: outputs}
}

// recorder wraps the fake and records every Output call, so tests can check
// which commands ran and in what order.
type recorder struct {
	*systemtest.Fake
	calls []string
}

func (r *recorder) Output(ctx context.Context, name string, args ...string) (string, error) {
	r.calls = append(r.calls, line(name, args...))

	return r.Fake.Output(ctx, name, args...)
}

func errText(err error) string {
	if err == nil {
		return ""
	}

	return err.Error()
}

func TestSwitch(t *testing.T) {
	tests := map[string]struct {
		desktop     desktop
		wantMenu    string
		wantCalls   []string
		wantStarted []string
		wantErr     string
	}{
		"extend turns both screens on": {
			desktop:   desktop{screens: twoScreens, prompt: constants.PromptDisplayMode, choice: constants.ChoiceExtend},
			wantMenu:  menuInput(allChoices...),
			wantCalls: []string{listScreens, stopMirror, screen(external, constants.ArgsOn), screen(laptop, constants.ArgsOn)},
		},
		"mirror shows the laptop screen on the external one": {
			desktop:     desktop{screens: twoScreens, prompt: constants.PromptDisplayMode, choice: constants.ChoiceMirror},
			wantMenu:    menuInput(allChoices...),
			wantCalls:   []string{listScreens, stopMirror, screen(external, constants.ArgsOn), screen(laptop, constants.ArgsOn), focus(external)},
			wantStarted: []string{line(constants.CmdMirror, laptop)},
		},
		"laptop only turns the external screen off last": {
			desktop:   desktop{screens: twoScreens, prompt: constants.PromptDisplayMode, choice: constants.ChoiceLaptopOnly},
			wantMenu:  menuInput(allChoices...),
			wantCalls: []string{listScreens, stopMirror, screen(laptop, constants.ArgsOn), screen(external, constants.ArgsOff)},
		},
		"external only turns the laptop screen off last": {
			desktop:   desktop{screens: twoScreens, prompt: constants.PromptDisplayMode, choice: constants.ChoiceExternalOnly},
			wantMenu:  menuInput(allChoices...),
			wantCalls: []string{listScreens, stopMirror, screen(external, constants.ArgsOn), screen(laptop, constants.ArgsOff)},
		},
		"settings opens the settings app": {
			desktop:     desktop{screens: twoScreens, prompt: constants.PromptDisplayMode, choice: constants.ChoiceSettings},
			wantMenu:    menuInput(allChoices...),
			wantCalls:   []string{listScreens, stopMirror},
			wantStarted: []string{line(constants.CmdSettings)},
		},
		"one screen offers only settings": {
			desktop:     desktop{screens: laptopAlone, prompt: constants.PromptSingleScreen, choice: constants.ChoiceSettings},
			wantMenu:    menuInput(constants.ChoiceSettings),
			wantCalls:   []string{listScreens, stopMirror},
			wantStarted: []string{line(constants.CmdSettings)},
		},
		"closing the menu changes nothing": {
			desktop:   desktop{screens: twoScreens, prompt: constants.PromptDisplayMode},
			wantMenu:  menuInput(allChoices...),
			wantCalls: []string{listScreens},
		},
		"a failed niri command is reported": {
			desktop: desktop{
				screens: twoScreens,
				prompt:  constants.PromptDisplayMode,
				choice:  constants.ChoiceExtend,
				failing: screen(laptop, constants.ArgsOn),
			},
			wantMenu:  menuInput(allChoices...),
			wantCalls: []string{listScreens, stopMirror, screen(external, constants.ArgsOn), screen(laptop, constants.ArgsOn)},
			wantErr:   niriError(constants.ArgsNiriOutput, laptop, constants.ArgsOn),
		},
		"niri not answering is reported": {
			desktop:   desktop{prompt: constants.PromptDisplayMode},
			wantCalls: []string{listScreens},
			wantErr:   fmt.Errorf(constants.ErrListScreensFmt, systemtest.ExitError{Line: listScreens}).Error(),
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			fake := tc.desktop.fake()
			r := &recorder{Fake: fake}
			err := Switcher{Sys: r}.Switch(context.Background())

			if got := errText(err); got != tc.wantErr {
				t.Errorf("error: expected: %#v, got: %#v", tc.wantErr, got)
			}

			if got := fake.Inputs[menuLine(tc.desktop.prompt)]; got != tc.wantMenu {
				t.Errorf("menu: expected: %#v, got: %#v", tc.wantMenu, got)
			}

			if !slices.Equal(r.calls, tc.wantCalls) {
				t.Errorf("commands: expected: %#v, got: %#v", tc.wantCalls, r.calls)
			}

			if !slices.Equal(fake.Started, tc.wantStarted) {
				t.Errorf("started: expected: %#v, got: %#v", tc.wantStarted, fake.Started)
			}
		})
	}
}

func TestApp(t *testing.T) {
	listErr := fmt.Errorf(constants.ErrListScreensFmt, systemtest.ExitError{Line: listScreens})
	notifyErr := systemtest.ExitError{Line: notifyLine(listErr.Error())}

	tests := map[string]struct {
		args       []string
		wantCode   int
		wantStdout string // text stdout must contain
		wantStderr string // text stderr must contain
		wantCalls  []string
	}{
		"--help shows help": {
			args:       []string{constants.OptHelp},
			wantStdout: fmt.Sprintf(constants.DisplayHelpUsageFmt, constants.DisplayModeName),
		},
		"-h shows help": {
			args:       []string{constants.OptHelpShort},
			wantStdout: fmt.Sprintf(constants.DisplayHelpUsageFmt, constants.DisplayModeName),
		},
		"an argument is a usage error": {
			args:       []string{"extend"},
			wantCode:   constants.ExitUsage,
			wantStderr: fmt.Sprintf(constants.ErrArgumentFmt, constants.DisplayModeName, "extend"),
		},
		"an error goes to stderr and a notification": {
			wantCode:   constants.ExitFailure,
			wantStderr: fmt.Sprintf(constants.ErrLineFmt, constants.DisplayModeName, listErr),
			wantCalls:  []string{listScreens, notifyLine(listErr.Error())},
		},
		"a failed notification is reported too": {
			wantCode:   constants.ExitFailure,
			wantStderr: fmt.Sprintf(constants.ErrNotifyFmt, constants.DisplayModeName, notifyErr),
			wantCalls:  []string{listScreens, notifyLine(listErr.Error())},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr strings.Builder

			r := &recorder{Fake: &systemtest.Fake{}} // niri isn't answering
			code := New(r, &stdout, &stderr).run(context.Background(), tc.args)

			if code != tc.wantCode {
				t.Errorf("exit code: expected: %#v, got: %#v", tc.wantCode, code)
			}

			if !strings.Contains(stdout.String(), tc.wantStdout) {
				t.Errorf("stdout: expected it to contain %#v, got: %#v", tc.wantStdout, stdout.String())
			}

			if !strings.Contains(stderr.String(), tc.wantStderr) {
				t.Errorf("stderr: expected it to contain %#v, got: %#v", tc.wantStderr, stderr.String())
			}

			if !slices.Equal(r.calls, tc.wantCalls) {
				t.Errorf("commands: expected: %#v, got: %#v", tc.wantCalls, r.calls)
			}
		})
	}
}
