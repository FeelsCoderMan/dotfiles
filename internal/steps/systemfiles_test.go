package steps

import (
	"fmt"
	"slices"
	"testing"

	"dotfiles/internal/constants"
	"dotfiles/internal/system"
	"dotfiles/internal/system/systemtest"
)

const fedoraZshenv = "# Fedora's zshenv\n"

func TestSystemFilesCheck(t *testing.T) {
	tests := map[string]struct {
		plasmaLogin bool
		wantErrs    []string
		wantWarns   []string
	}{
		"ready": {
			plasmaLogin: true,
		},
		"without Plasma Login the login screen is skipped": {
			wantWarns: []string{fmt.Sprintf(constants.MsgNoPlasmaLoginFmt, constants.StepSystem)},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			s := SystemFiles{Env: newEnv(t, &systemtest.Fake{}, nil), Root: t.TempDir()}

			if tc.plasmaLogin {
				write(t, s.loginConf(), "")
			}

			errs, warns := messages(s.Check(ctx))

			if !slices.Equal(errs, tc.wantErrs) {
				t.Errorf("errors: expected: %#v, got: %#v", tc.wantErrs, errs)
			}

			if !slices.Equal(warns, tc.wantWarns) {
				t.Errorf("warnings: expected: %#v, got: %#v", tc.wantWarns, warns)
			}
		})
	}
}

func TestSystemFilesPlanAndApply(t *testing.T) {
	tests := map[string]struct {
		zshenv      string   // "" means /etc/zshenv is missing
		loginConf   string   // "" means Plasma Login isn't installed
		wantPending []string // item IDs
	}{
		"fresh Fedora with Plasma Login": {
			zshenv:      fedoraZshenv,
			loginConf:   "[Autologin]\n#Session=\n",
			wantPending: []string{constants.ItemZdotdir, constants.ItemPreselect},
		},
		"without Plasma Login only ZDOTDIR is set": {
			zshenv:      fedoraZshenv,
			wantPending: []string{constants.ItemZdotdir},
		},
		"a missing zshenv is created": {
			wantPending: []string{constants.ItemZdotdir},
		},
		"ZDOTDIR set by hand counts as in place": {
			zshenv: fedoraZshenv + "  export   ZDOTDIR=/somewhere/else\n",
		},
		"everything in place": {
			zshenv:    fedoraZshenv + constants.ZdotdirLine + "\n",
			loginConf: "[Greeter]\n" + constants.PreselectLine + "\n",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			sys := &systemtest.Fake{}
			env := newEnv(t, sys, nil)
			s := SystemFiles{Env: env, Root: t.TempDir()}

			if tc.zshenv != "" {
				write(t, s.zshenv(), tc.zshenv)
			}

			if tc.loginConf != "" {
				write(t, s.loginConf(), tc.loginConf)
			}

			pending := pendingOf(mustPlan(t, s))

			var ids []string

			for _, it := range pending {
				ids = append(ids, it.ID)
			}

			if !slices.Equal(ids, tc.wantPending) {
				t.Fatalf("pending: expected: %#v, got: %#v", tc.wantPending, ids)
			}

			if err := s.Apply(ctx, pending); err != nil {
				t.Fatal(err)
			}

			commands := map[string]string{
				constants.ItemZdotdir: cmdline(constants.CmdSudo, system.Args(constants.ArgsShScript,
					constants.AppendLineScript, constants.CmdSh, constants.ZdotdirLine, s.zshenv())...),
				constants.ItemPreselect: cmdline(constants.CmdSudo, system.Args(constants.ArgsShScript,
					constants.AppendPreselectScript, constants.CmdSh, constants.PreselectLine, s.loginConf())...),
			}

			var want []string

			for _, id := range tc.wantPending {
				want = append(want, commands[id])
			}

			if !slices.Equal(sys.Ran, want) {
				t.Errorf("commands: expected: %#v, got: %#v", want, sys.Ran)
			}
		})
	}
}
