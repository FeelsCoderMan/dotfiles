package steps

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"dotfiles/internal/constants"
	"dotfiles/internal/installer"
	"dotfiles/internal/system"
)

// Shell installs oh-my-zsh, zsh-autosuggestions and the JetBrainsMono Nerd
// Font, and makes zsh the login shell.
type Shell struct {
	Env
}

func (s Shell) Name() string {
	return constants.StepShell
}

func (s Shell) ohMyZshDir() string {
	return filepath.Join(s.Home, constants.OhMyZshPath)
}

func (s Shell) pluginDir() string {
	return filepath.Join(s.Home, constants.AutosuggestionsPath)
}

func (s Shell) fontDir() string {
	return filepath.Join(s.Home, constants.FontPath)
}

func (s Shell) Check(ctx context.Context) []installer.Problem {
	return checkURLs(ctx, s.Sys, constants.OhMyZshRepo, constants.AutosuggestionsRepo, constants.NerdFontURL)
}

func (s Shell) Plan(ctx context.Context) ([]installer.Item, error) {
	return []installer.Item{
		{
			ID:    constants.ItemOhMyZsh,
			Group: constants.GroupShell,
			Name:  constants.NameOhMyZsh,
			From:  constants.OhMyZshRepo,
			To:    tilde(s.Home, s.ohMyZshDir()),
			Done:  exists(s.ohMyZshDir()),
		},
		{
			ID:    constants.ItemAutosuggestions,
			Group: constants.GroupShell,
			Name:  constants.NameAutosuggestions,
			From:  constants.AutosuggestionsRepo,
			To:    tilde(s.Home, s.pluginDir()),
			Done:  exists(s.pluginDir()),
		},
		{
			ID:    constants.ItemFont,
			Group: constants.GroupShell,
			Name:  constants.NameFont,
			From:  constants.NerdFontURL,
			To:    tilde(s.Home, s.fontDir()),
			Done:  exists(s.fontDir()),
		},
		{
			ID:    constants.ItemLoginShell,
			Group: constants.GroupShell,
			Name:  constants.NameLoginShell,
			From:  constants.FromLoginShell,
			Done:  filepath.Base(s.loginShell(ctx)) == constants.CmdZsh,
		},
	}, nil
}

// loginShell returns the user's login shell from the passwd database.
func (s Shell) loginShell(ctx context.Context) string {
	out, err := s.Sys.Output(ctx, constants.CmdGetent, system.Args(constants.ArgsGetentPasswd, s.User)...)
	if err != nil {
		return ""
	}

	f := strings.Split(strings.TrimSpace(out), constants.PasswdSeparator)

	return f[len(f)-1]
}

func (s Shell) Apply(ctx context.Context, pending []installer.Item) error {
	for _, it := range pending {
		var err error

		switch it.ID {
		case constants.ItemOhMyZsh:
			err = s.Sys.Run(ctx, constants.CmdGit, system.Args(constants.ArgsGitClone, constants.OhMyZshRepo, s.ohMyZshDir())...)
		case constants.ItemAutosuggestions:
			err = s.Sys.Run(ctx, constants.CmdGit, system.Args(constants.ArgsGitClone, constants.AutosuggestionsRepo, s.pluginDir())...)
		case constants.ItemFont:
			err = s.installFont(ctx)
		case constants.ItemLoginShell:
			err = s.useZsh(ctx)
		default:
			err = fmt.Errorf(constants.ErrUnknownItemFmt, it.ID)
		}

		if err != nil {
			return fmt.Errorf(constants.ErrWrapFmt, it.Name, err)
		}
	}

	return nil
}

// useZsh makes zsh the user's login shell.
func (s Shell) useZsh(ctx context.Context) error {
	zsh, err := s.Sys.LookPath(constants.CmdZsh)
	if err != nil {
		return err
	}

	return s.Sys.Run(ctx, constants.CmdChsh, system.Args(constants.ArgsChshShell, zsh)...)
}

// installFont downloads the font zip, unpacks it into fontDir and refreshes
// the font cache. A failed unpack leaves no half-filled folder behind.
func (s Shell) installFont(ctx context.Context) (err error) {
	body, err := s.Sys.Fetch(ctx, constants.NerdFontURL)
	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(err, body.Close())
	}()

	tmp, err := os.CreateTemp("", constants.FontTempPattern)
	if err != nil {
		return err
	}

	// Close before Remove: the deferred calls run in reverse order.
	defer func() {
		err = errors.Join(err, os.Remove(tmp.Name()))
	}()

	defer func() {
		err = errors.Join(err, tmp.Close())
	}()

	size, err := io.Copy(tmp, body)
	if err != nil {
		return err
	}

	zr, err := zip.NewReader(tmp, size)
	if err != nil {
		return err
	}

	if err := unzip(zr, s.fontDir()); err != nil {
		return errors.Join(err, os.RemoveAll(s.fontDir()))
	}

	return s.Sys.Run(ctx, constants.CmdFcCache, constants.ArgsFcCache...)
}

// unzip extracts the regular files of zr into dir, refusing any entry that
// would land outside dir.
func unzip(zr *zip.Reader, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	for _, f := range zr.File {
		if !f.Mode().IsRegular() {
			continue
		}

		dest := filepath.Join(dir, f.Name)
		if !strings.HasPrefix(dest, filepath.Clean(dir)+string(os.PathSeparator)) {
			return fmt.Errorf(constants.ErrZipOutsideFmt, f.Name, dir)
		}

		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}

		if err := extract(f, dest); err != nil {
			return err
		}
	}

	return nil
}

func extract(f *zip.File, dest string) (err error) {
	r, err := f.Open()
	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(err, r.Close())
	}()

	w, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	if _, err := io.Copy(w, r); err != nil {
		return errors.Join(err, w.Close())
	}

	return w.Close()
}
