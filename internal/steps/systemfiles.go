package steps

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"dotfiles/internal/constants"
	"dotfiles/internal/installer"
	"dotfiles/internal/system"
)

// SystemFiles changes files under /etc: it points zsh at ~/.config/zsh and
// makes Plasma Login preselect the niri session.
type SystemFiles struct {
	Env
	Root string // prefix for /etc paths; constants.RootDir when empty (tests use a temp dir)
}

var (
	preselectSet = regexp.MustCompile(constants.PreselectPattern)
	zdotdirSet   = regexp.MustCompile(constants.ZdotdirPattern)
)

func (s SystemFiles) Name() string {
	return constants.StepSystem
}

func (s SystemFiles) root(path string) string {
	root := s.Root
	if root == "" {
		root = constants.RootDir
	}

	return filepath.Join(root, path)
}

func (s SystemFiles) zshenv() string {
	return s.root(constants.ZshEnvPath)
}

func (s SystemFiles) loginConf() string {
	return s.root(constants.PlasmaLoginConfPath)
}

func (s SystemFiles) Check(context.Context) []installer.Problem {
	if !exists(s.loginConf()) {
		return []installer.Problem{installer.Warnf(constants.MsgNoPlasmaLoginFmt, constants.StepSystem)}
	}

	return nil
}

func (s SystemFiles) Plan(context.Context) ([]installer.Item, error) {
	zdotdir, err := s.zdotdirItem()
	if err != nil {
		return nil, err
	}

	items := []installer.Item{zdotdir}

	return append(items, s.loginItems()...), nil
}

// zdotdirItem plans the ZDOTDIR line in /etc/zshenv. A missing zshenv is
// fine: appending creates it.
func (s SystemFiles) zdotdirItem() (installer.Item, error) {
	env, err := os.ReadFile(s.zshenv())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return installer.Item{}, err
	}

	return installer.Item{
		ID:    constants.ItemZdotdir,
		Group: constants.GroupSystem,
		Name:  constants.NameZdotdir,
		From:  constants.ZdotdirLine,
		To:    s.zshenv(),
		Done:  zdotdirSet.Match(env),
	}, nil
}

// loginItems plans the Plasma Login setting; none when Plasma Login isn't
// installed.
func (s SystemFiles) loginItems() []installer.Item {
	conf, err := os.ReadFile(s.loginConf())
	if err != nil {
		return nil
	}

	return []installer.Item{{
		ID:    constants.ItemPreselect,
		Group: constants.GroupSystem,
		Name:  constants.NamePreselect,
		From:  constants.PreselectLine,
		To:    s.loginConf(),
		Done:  preselectSet.Match(conf),
	}}
}

func (s SystemFiles) Apply(ctx context.Context, pending []installer.Item) error {
	for _, it := range pending {
		var err error

		switch it.ID {
		case constants.ItemZdotdir:
			err = s.Sys.Run(ctx, constants.CmdSudo, system.Args(constants.ArgsShScript,
				constants.AppendLineScript, constants.CmdSh, constants.ZdotdirLine, s.zshenv())...)
		case constants.ItemPreselect:
			err = s.Sys.Run(ctx, constants.CmdSudo, system.Args(constants.ArgsShScript,
				constants.AppendPreselectScript, constants.CmdSh, constants.PreselectLine, s.loginConf())...)
		}

		if err != nil {
			return err
		}
	}

	return nil
}
