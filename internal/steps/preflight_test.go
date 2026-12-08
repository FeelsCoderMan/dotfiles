package steps

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"dotfiles/internal/constants"
	"dotfiles/internal/system/systemtest"
)

func TestPreflightCheck(t *testing.T) {
	tests := map[string]struct {
		uid           int
		osRelease     string // "" means the file is missing
		commands      []string
		wantRoot      bool
		wantNotFedora bool
		wantMissing   []string
	}{
		"ready": {
			uid:       1000,
			osRelease: "NAME=Fedora\n" + constants.FedoraID + "\n",
			commands:  constants.RequiredCommands,
		},
		"running as root": {
			uid:       0,
			osRelease: constants.FedoraID + "\n",
			commands:  constants.RequiredCommands,
			wantRoot:  true,
		},
		"not Fedora": {
			uid:           1000,
			osRelease:     "ID=ubuntu\n",
			commands:      constants.RequiredCommands,
			wantNotFedora: true,
		},
		"no os-release": {
			uid:           1000,
			commands:      constants.RequiredCommands,
			wantNotFedora: true,
		},
		"missing commands": {
			uid:         1000,
			osRelease:   constants.FedoraID + "\n",
			commands:    []string{constants.CmdSudo},
			wantMissing: slices.DeleteFunc(slices.Clone(constants.RequiredCommands), isSudo),
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			paths := map[string]string{}

			for _, c := range tc.commands {
				paths[c] = "/usr/bin/" + c
			}

			osRelease := filepath.Join(t.TempDir(), "os-release")

			if tc.osRelease != "" {
				write(t, osRelease, tc.osRelease)
			}

			var want []string

			if tc.wantRoot {
				want = append(want, constants.MsgRoot)
			}

			if tc.wantNotFedora {
				want = append(want, fmt.Sprintf(constants.MsgNotFedoraFmt, osRelease, constants.FedoraID))
			}

			for _, c := range tc.wantMissing {
				want = append(want, fmt.Sprintf(constants.MsgNoCommandFmt, c))
			}

			p := Preflight{
				Env:       newEnv(t, &systemtest.Fake{Paths: paths}, nil),
				OSRelease: osRelease,
				UID:       tc.uid,
			}

			errs, warns := messages(p.Check(ctx))

			if !slices.Equal(errs, want) {
				t.Errorf("errors: expected: %#v, got: %#v", want, errs)
			}

			if len(warns) > 0 {
				t.Errorf("warnings: expected none, got: %#v", warns)
			}
		})
	}
}

func isSudo(c string) bool {
	return c == constants.CmdSudo
}
