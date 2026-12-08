package steps

import (
	"context"
	"os"
	"strings"

	"dotfiles/internal/constants"
	"dotfiles/internal/installer"
)

// Preflight checks the machine itself. It plans nothing.
type Preflight struct {
	Env
	OSRelease string // path to os-release; constants.OSReleasePath when empty
	UID       int
}

func (p Preflight) Name() string {
	return constants.StepPreflight
}

func (p Preflight) Check(ctx context.Context) []installer.Problem {
	var ps []installer.Problem

	if p.UID == 0 {
		ps = append(ps, installer.Errorf(constants.MsgRoot))
	}

	path := p.OSRelease
	if path == "" {
		path = constants.OSReleasePath
	}

	if b, err := os.ReadFile(path); err != nil || !hasLine(string(b), constants.FedoraID) {
		ps = append(ps, installer.Errorf(constants.MsgNotFedoraFmt, path, constants.FedoraID))
	}

	for _, c := range constants.RequiredCommands {
		if _, err := p.Sys.LookPath(c); err != nil {
			ps = append(ps, installer.Errorf(constants.MsgNoCommandFmt, c))
		}
	}

	return ps
}

func (p Preflight) Plan(context.Context) ([]installer.Item, error) {
	return nil, nil
}

func (p Preflight) Apply(context.Context, []installer.Item) error {
	return nil
}

func hasLine(s, want string) bool {
	for _, l := range strings.Split(s, constants.Newline) {
		if strings.TrimSpace(l) == want {
			return true
		}
	}

	return false
}
