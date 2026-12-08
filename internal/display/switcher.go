// Package display switches between screen layouts on niri: extend, mirror,
// or one screen only. It asks through Noctalia's launcher menu.
package display

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"dotfiles/internal/constants"
	"dotfiles/internal/system"
)

// Switcher asks which screen layout to use and applies it.
type Switcher struct {
	Sys system.System
}

// Switch shows the menu and applies the choice. Closing the menu without
// choosing changes nothing.
func (s Switcher) Switch(ctx context.Context) error {
	laptop, external, err := s.screens(ctx)
	if err != nil {
		return err
	}

	prompt, choices := menu(laptop, external)

	choice, err := s.ask(ctx, prompt, choices)
	if err != nil {
		return err
	}

	if choice == "" {
		return nil
	}

	if err := s.stopMirror(ctx); err != nil {
		return err
	}

	return s.apply(ctx, choice, laptop, external)
}

// screens returns the names of the laptop screen and of one external screen.
// Either is empty when there isn't one.
func (s Switcher) screens(ctx context.Context) (laptop, external string, err error) {
	out, err := s.Sys.Output(ctx, constants.CmdNiri, constants.ArgsNiriOutputs...)
	if err != nil {
		return "", "", fmt.Errorf(constants.ErrListScreensFmt, err)
	}

	var outputs map[string]json.RawMessage

	if err := json.Unmarshal([]byte(out), &outputs); err != nil {
		return "", "", fmt.Errorf(constants.ErrReadScreensFmt, err)
	}

	names := make([]string, 0, len(outputs))

	for name := range outputs {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		isLaptop := strings.HasPrefix(name, constants.InternalScreenPrefix)

		switch {
		case isLaptop && laptop == "":
			laptop = name
		case !isLaptop && external == "":
			external = name
		}
	}

	return laptop, external, nil
}

// menu returns the prompt and the choices that make sense for the screens
// found. Without both a laptop and an external screen there is nothing to
// switch between, so only the settings app is offered.
func menu(laptop, external string) (string, []string) {
	if laptop == "" || external == "" {
		return constants.PromptSingleScreen, []string{constants.ChoiceSettings}
	}

	return constants.PromptDisplayMode, []string{
		constants.ChoiceExtend,
		constants.ChoiceMirror,
		constants.ChoiceLaptopOnly,
		constants.ChoiceExternalOnly,
		constants.ChoiceSettings,
	}
}

// ask shows the choices in Noctalia's launcher and returns the one picked,
// or "" when the menu was closed.
func (s Switcher) ask(ctx context.Context, prompt string, choices []string) (string, error) {
	input := strings.Join(choices, constants.MenuSeparator) + constants.MenuSeparator

	out, err := s.Sys.Filter(ctx, input, constants.CmdNoctalia, system.Args(constants.ArgsDmenu, prompt)...)
	if _, exited := system.ExitCode(err); exited {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf(constants.ErrMenuFmt, err)
	}

	return strings.TrimSpace(out), nil
}

// stopMirror ends a running mirror window, if there is one.
func (s Switcher) stopMirror(ctx context.Context) error {
	_, err := s.Sys.Output(ctx, constants.CmdPkill, system.Args(constants.ArgsPkillExact, constants.CmdMirror)...)

	// No match means no mirror was running.
	if code, exited := system.ExitCode(err); exited && code == constants.PkillNoMatch {
		return nil
	}

	return err
}

func (s Switcher) apply(ctx context.Context, choice, laptop, external string) error {
	switch choice {
	case constants.ChoiceExtend:
		return s.screensOn(ctx, map[string]bool{laptop: true, external: true})
	case constants.ChoiceMirror:
		if err := s.screensOn(ctx, map[string]bool{laptop: true, external: true}); err != nil {
			return err
		}

		if err := s.niri(ctx, system.Args(constants.ArgsNiriFocus, external)...); err != nil {
			return err
		}

		return s.Sys.Start(constants.CmdMirror, laptop)
	case constants.ChoiceLaptopOnly:
		return s.screensOn(ctx, map[string]bool{laptop: true, external: false})
	case constants.ChoiceExternalOnly:
		return s.screensOn(ctx, map[string]bool{external: true, laptop: false})
	case constants.ChoiceSettings:
		return s.Sys.Start(constants.CmdSettings)
	}

	// Anything else was typed into the menu rather than picked: ignore it.
	return nil
}

// screensOn turns screens on before turning any off, so there is never a
// moment with no screen at all.
func (s Switcher) screensOn(ctx context.Context, want map[string]bool) error {
	for _, on := range []bool{true, false} {
		names := make([]string, 0, len(want))

		for name, state := range want {
			if state == on {
				names = append(names, name)
			}
		}

		sort.Strings(names)

		for _, name := range names {
			if err := s.niri(ctx, constants.ArgsNiriOutput, name, onOff(on)); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s Switcher) niri(ctx context.Context, args ...string) error {
	if _, err := s.Sys.Output(ctx, constants.CmdNiri, system.Args(constants.ArgsNiriMsg, args...)...); err != nil {
		return fmt.Errorf(constants.ErrNiriFmt, strings.Join(args, constants.Space), err)
	}

	return nil
}

func onOff(on bool) string {
	if on {
		return constants.ArgsOn
	}

	return constants.ArgsOff
}
