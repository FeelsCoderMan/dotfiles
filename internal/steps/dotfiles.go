package steps

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"dotfiles/internal/constants"
	"dotfiles/internal/installer"
	"dotfiles/internal/system"
)

// Dotfiles points chezmoi at this repo, copies the configs into $HOME and
// builds display-mode and software-update. chezmoi asks before overwriting
// a file the user has changed.
type Dotfiles struct {
	Env
}

func (d Dotfiles) Name() string {
	return constants.StepDotfiles
}

func (d Dotfiles) chezmoiConfig() string {
	return filepath.Join(d.Home, constants.ChezmoiConfigPath)
}

func (d Dotfiles) displayMode() string {
	return filepath.Join(d.Home, constants.DisplayModePath)
}

func (d Dotfiles) softwareUpdate() string {
	return filepath.Join(d.Home, constants.SoftwareUpdatePath)
}

// program is a Go program in this repo that the step builds into $HOME.
type program struct {
	id, name, pkg, path string
}

func (d Dotfiles) programs() []program {
	return []program{
		{constants.ItemDisplayMode, constants.DisplayModeName, constants.DisplayModePackage, d.displayMode()},
		{constants.ItemSoftwareUpdate, constants.SoftwareUpdateName, constants.SoftwareUpdatePackage, d.softwareUpdate()},
	}
}

var (
	sourceDirLine = regexp.MustCompile(constants.SourceDirPattern)
	attrPrefix    = regexp.MustCompile(constants.AttrPrefixPattern)
)

func (d Dotfiles) Check(context.Context) []installer.Problem {
	var ps []installer.Problem

	targets, err := d.targets()
	if err != nil {
		ps = append(ps, installer.Errorf(constants.MsgReadConfigsFmt, err))
	} else if len(targets) == 0 {
		ps = append(ps, installer.Errorf(constants.MsgNoConfigsFmt, constants.ChezmoiDotPrefix, d.Repo))
	}

	if p, ok := d.otherRepo(); ok {
		ps = append(ps, p)
	}

	names := make([]string, 0, len(constants.OptionalTools))

	for n := range constants.OptionalTools {
		names = append(names, n)
	}

	sort.Strings(names)

	for _, n := range names {
		if !exists(filepath.Join(d.Home, constants.OptionalTools[n])) {
			ps = append(ps, installer.Warnf(constants.MsgOptionalToolFmt, n, constants.OptionalTools[n]))
		}
	}

	return ps
}

// otherRepo reports whether chezmoi is already set up for a different repo.
func (d Dotfiles) otherRepo() (installer.Problem, bool) {
	b, err := os.ReadFile(d.chezmoiConfig())
	if err != nil {
		return installer.Problem{}, false
	}

	m := sourceDirLine.FindSubmatch(b)
	if m == nil {
		return installer.Problem{}, false
	}

	src := string(m[1])
	if rest, ok := strings.CutPrefix(src, constants.HomePrefix); ok {
		src = filepath.Join(d.Home, rest)
	}

	if filepath.Clean(src) == filepath.Clean(d.Repo) {
		return installer.Problem{}, false
	}

	return installer.Errorf(constants.MsgOtherRepoFmt, tilde(d.Home, d.chezmoiConfig()), src, d.Repo), true
}

func (d Dotfiles) Plan(ctx context.Context) ([]installer.Item, error) {
	targets, err := d.targets()
	if err != nil {
		return nil, err
	}

	group := fmt.Sprintf(constants.GroupDotfilesFmt, d.Home)
	changed, known := d.changed(ctx)

	items := []installer.Item{{
		ID:    constants.ItemChezmoiConfig,
		Group: group,
		Name:  constants.NameChezmoiConfig,
		From:  fmt.Sprintf(constants.FromChezmoiConfigFmt, d.Repo),
		To:    tilde(d.Home, d.chezmoiConfig()),
		Done:  exists(d.chezmoiConfig()),
	}}

	for _, t := range groupTargets(targets) {
		done := known

		for c := range changed {
			if c == t || strings.HasPrefix(c, t) {
				done = false
			}
		}

		items = append(items, installer.Item{
			ID:    constants.ItemConfigFile,
			Group: group,
			Name:  constants.HomePrefix + t,
			Done:  done,
		})
	}

	for _, p := range d.programs() {
		built, err := d.upToDate(p.path)
		if err != nil {
			return nil, err
		}

		items = append(items, installer.Item{
			ID:    p.id,
			Group: group,
			Name:  p.name,
			From:  fmt.Sprintf(constants.FromBuiltFmt, p.pkg),
			To:    tilde(d.Home, p.path),
			Done:  built,
		})
	}

	return items, nil
}

func (d Dotfiles) Apply(ctx context.Context, pending []installer.Item) error {
	files := false
	build := map[string]bool{}

	for _, it := range pending {
		switch it.ID {
		case constants.ItemChezmoiConfig:
			if err := d.writeChezmoiConfig(); err != nil {
				return err
			}
		case constants.ItemConfigFile:
			files = true
		case constants.ItemDisplayMode, constants.ItemSoftwareUpdate:
			build[it.ID] = true
		}
	}

	if files {
		if err := d.Sys.Run(ctx, constants.CmdChezmoi, system.Args(constants.ArgsChezmoiApply, d.Repo)...); err != nil {
			return err
		}
	}

	for _, p := range d.programs() {
		if !build[p.id] {
			continue
		}

		args := system.Args([]string{constants.ArgsGoDir, d.Repo}, constants.ArgsGoBuild...)
		args = append(args, p.path, p.pkg)

		if err := d.Sys.Run(ctx, constants.CmdGo, args...); err != nil {
			return err
		}
	}

	return nil
}

func (d Dotfiles) writeChezmoiConfig() error {
	if err := os.MkdirAll(filepath.Dir(d.chezmoiConfig()), 0o755); err != nil {
		return err
	}

	return os.WriteFile(d.chezmoiConfig(), fmt.Appendf(nil, constants.ChezmoiConfig, d.Repo), 0o644)
}

// upToDate reports whether the program built at path is newer than every
// Go source file in the repo.
func (d Dotfiles) upToDate(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, nil // not built yet
	}

	newest, err := d.newestSource()
	if err != nil {
		return false, err
	}

	return !info.ModTime().Before(newest), nil
}

// newestSource returns the latest modification time among the Go sources.
func (d Dotfiles) newestSource() (time.Time, error) {
	var newest time.Time

	for _, src := range constants.GoSources {
		root := filepath.Join(d.Repo, src)

		if !exists(root) {
			continue
		}

		err := filepath.WalkDir(root, func(path string, de fs.DirEntry, err error) error {
			if err != nil || de.IsDir() {
				return err
			}

			info, err := de.Info()
			if err != nil {
				return err
			}

			if info.ModTime().After(newest) {
				newest = info.ModTime()
			}

			return nil
		})

		if err != nil {
			return time.Time{}, err
		}
	}

	return newest, nil
}

// targets lists every config file in the repo as its path under $HOME,
// using chezmoi's naming: dot_x becomes .x, executable_x becomes x.
func (d Dotfiles) targets() ([]string, error) {
	entries, err := os.ReadDir(d.Repo)
	if err != nil {
		return nil, err
	}

	var out []string

	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), constants.ChezmoiDotPrefix) {
			continue
		}

		err := filepath.WalkDir(filepath.Join(d.Repo, e.Name()), func(path string, de fs.DirEntry, err error) error {
			if err != nil || de.IsDir() {
				return err
			}

			rel, err := filepath.Rel(d.Repo, path)
			if err != nil {
				return err
			}

			out = append(out, targetName(rel))

			return nil
		})

		if err != nil {
			return nil, err
		}
	}

	sort.Strings(out)

	return out, nil
}

// targetName turns a chezmoi source path into its target path.
func targetName(src string) string {
	parts := strings.Split(filepath.ToSlash(src), constants.PathSeparator)

	for i, p := range parts {
		p = attrPrefix.ReplaceAllString(p, "")

		if rest, ok := strings.CutPrefix(p, constants.ChezmoiDotPrefix); ok {
			p = constants.HiddenPrefix + rest
		}

		parts[i] = strings.TrimSuffix(p, constants.ChezmoiTemplate)
	}

	return strings.Join(parts, constants.PathSeparator)
}

// groupTargets shows each app under ~/.config as one folder.
func groupTargets(targets []string) []string {
	seen := map[string]bool{}

	var out []string

	for _, t := range targets {
		parts := strings.SplitN(t, constants.PathSeparator, 3)
		if len(parts) == 3 && parts[0] == constants.ConfigDir {
			t = constants.ConfigDir + constants.PathSeparator + parts[1] + constants.PathSeparator
		}

		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}

	return out
}

// changed returns the targets that differ from the repo. known is false when
// chezmoi can't tell (for example, before it's installed); then nothing
// counts as in place.
func (d Dotfiles) changed(ctx context.Context) (changed map[string]bool, known bool) {
	if _, err := d.Sys.LookPath(constants.CmdChezmoi); err != nil {
		return nil, false
	}

	out, err := d.Sys.Output(ctx, constants.CmdChezmoi, system.Args(constants.ArgsChezmoiStatus, d.Repo)...)
	if err != nil {
		return nil, false
	}

	changed = map[string]bool{}

	// Each line is two status letters, a space, then the path.
	for _, l := range strings.Split(out, constants.Newline) {
		if len(l) > 3 {
			changed[strings.TrimSpace(l[3:])] = true
		}
	}

	return changed, true
}
