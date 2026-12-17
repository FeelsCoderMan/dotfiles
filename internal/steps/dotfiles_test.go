package steps

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"dotfiles/internal/constants"
	"dotfiles/internal/system"
	"dotfiles/internal/system/systemtest"
)

// configRepo is a repo with configs inside and outside ~/.config, and files
// that aren't configs.
var configRepo = map[string]string{
	"dot_zshrc":                      "x",
	"dot_tmux.conf":                  "x",
	"dot_config/kitty/kitty.conf":    "x",
	"dot_config/kitty/themes/a.conf": "x",
	"dot_config/niri/config.kdl":     "x",
	constants.DNFListPath:            "not a config",
	"README.md":                      "not a config",
}

func TestTargetName(t *testing.T) {
	tests := map[string]struct {
		src  string
		want string
	}{
		"hidden file":        {src: "dot_zshrc", want: ".zshrc"},
		"hidden in a folder": {src: "dot_config/nvim/dot_gitignore", want: ".config/nvim/.gitignore"},
		"executable":         {src: "dot_local/bin/executable_tool", want: ".local/bin/tool"},
		"private template":   {src: "dot_config/app/private_secret.tmpl", want: ".config/app/secret"},
		"several attributes": {src: "dot_local/bin/private_executable_tool", want: ".local/bin/tool"},
		"plain name":         {src: "dot_config/zsh/plain", want: ".config/zsh/plain"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := targetName(tc.src); got != tc.want {
				t.Errorf("expected: %#v, got: %#v", tc.want, got)
			}
		})
	}
}

func TestDotfilesCheck(t *testing.T) {
	var allTools []string

	for n := range constants.OptionalTools {
		allTools = append(allTools, n)
	}

	slices.Sort(allTools)

	tests := map[string]struct {
		sourceDir     string // chezmoi's sourceDir under $HOME; "" means no settings, "." means this repo
		installed     []string
		wantOtherRepo bool
		wantMissing   []string
	}{
		"fresh home": {
			wantMissing: allTools,
		},
		"chezmoi already points at this repo": {
			sourceDir: ".",
			installed: allTools,
		},
		"chezmoi points at another repo": {
			sourceDir:     "elsewhere",
			installed:     allTools,
			wantOtherRepo: true,
		},
		"some optional tools missing": {
			installed:   allTools[:1],
			wantMissing: allTools[1:],
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			env := newEnv(t, &systemtest.Fake{}, configRepo)
			d := Dotfiles{env}

			switch tc.sourceDir {
			case "":
			case ".":
				write(t, d.chezmoiConfig(), fmt.Sprintf(constants.ChezmoiConfig, env.Repo))
			default:
				write(t, d.chezmoiConfig(), fmt.Sprintf(constants.ChezmoiConfig, constants.HomePrefix+tc.sourceDir))
			}

			for _, n := range tc.installed {
				write(t, filepath.Join(env.Home, constants.OptionalTools[n]), "")
			}

			var wantErrs, wantWarns []string

			if tc.wantOtherRepo {
				other := filepath.Join(env.Home, tc.sourceDir)
				wantErrs = append(wantErrs, fmt.Sprintf(constants.MsgOtherRepoFmt, tilde(env.Home, d.chezmoiConfig()), other, env.Repo))
			}

			for _, n := range tc.wantMissing {
				wantWarns = append(wantWarns, fmt.Sprintf(constants.MsgOptionalToolFmt, n, constants.OptionalTools[n]))
			}

			errs, warns := messages(d.Check(ctx))

			if !slices.Equal(errs, wantErrs) {
				t.Errorf("errors: expected: %#v, got: %#v", wantErrs, errs)
			}

			if !slices.Equal(warns, wantWarns) {
				t.Errorf("warnings: expected: %#v, got: %#v", wantWarns, warns)
			}
		})
	}
}

func TestDotfilesPlan(t *testing.T) {
	allItems := []string{constants.NameChezmoiConfig, "~/.config/kitty/", "~/.config/niri/", "~/.tmux.conf", "~/.zshrc", constants.DisplayModeName, constants.SoftwareUpdateName}

	tests := map[string]struct {
		chezmoi     bool   // chezmoi is installed
		status      string // what chezmoi status prints
		wantPending []string
	}{
		"without chezmoi everything is pending": {
			wantPending: allItems,
		},
		"changed files are pending, a folder once": {
			chezmoi:     true,
			status:      " M .config/kitty/kitty.conf\n M .config/kitty/themes/a.conf\n M .zshrc\n",
			wantPending: []string{constants.NameChezmoiConfig, "~/.config/kitty/", "~/.zshrc", constants.DisplayModeName, constants.SoftwareUpdateName},
		},
		"nothing changed": {
			chezmoi:     true,
			wantPending: []string{constants.NameChezmoiConfig, constants.DisplayModeName, constants.SoftwareUpdateName},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			sys := &systemtest.Fake{}
			env := newEnv(t, sys, configRepo)

			if tc.chezmoi {
				sys.Paths = map[string]string{constants.CmdChezmoi: "/usr/bin/chezmoi"}
				status := cmdline(constants.CmdChezmoi, system.Args(constants.ArgsChezmoiStatus, env.Repo)...)
				sys.Outputs = map[string]string{status: tc.status}
			}

			items := mustPlan(t, Dotfiles{env})

			if got := names(items); !slices.Equal(got, allItems) {
				t.Errorf("items: expected: %#v, got: %#v", allItems, got)
			}

			if got := names(pendingOf(items)); !slices.Equal(got, tc.wantPending) {
				t.Errorf("pending: expected: %#v, got: %#v", tc.wantPending, got)
			}
		})
	}
}

func TestDotfilesApply(t *testing.T) {
	tests := map[string]struct {
		pending      []string // item IDs to apply
		wantSettings bool
		wantChezmoi  bool
		wantBuild    []string // packages built, in order
	}{
		"everything pending": {
			pending:      []string{constants.ItemChezmoiConfig, constants.ItemConfigFile, constants.ItemDisplayMode, constants.ItemSoftwareUpdate},
			wantSettings: true,
			wantChezmoi:  true,
			wantBuild:    []string{constants.DisplayModePackage, constants.SoftwareUpdatePackage},
		},
		"only chezmoi settings": {
			pending:      []string{constants.ItemChezmoiConfig},
			wantSettings: true,
		},
		"only config files": {
			pending:     []string{constants.ItemConfigFile},
			wantChezmoi: true,
		},
		"only display-mode": {
			pending:   []string{constants.ItemDisplayMode},
			wantBuild: []string{constants.DisplayModePackage},
		},
		"only software-update": {
			pending:   []string{constants.ItemSoftwareUpdate},
			wantBuild: []string{constants.SoftwareUpdatePackage},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			sys := &systemtest.Fake{}
			env := newEnv(t, sys, configRepo)
			d := Dotfiles{env}

			if err := d.Apply(ctx, withIDs(mustPlan(t, d), tc.pending)); err != nil {
				t.Fatal(err)
			}

			var want []string

			if tc.wantChezmoi {
				want = append(want, cmdline(constants.CmdChezmoi, system.Args(constants.ArgsChezmoiApply, env.Repo)...))
			}

			outputs := map[string]string{
				constants.DisplayModePackage:    d.displayMode(),
				constants.SoftwareUpdatePackage: d.softwareUpdate(),
			}

			for _, pkg := range tc.wantBuild {
				build := system.Args([]string{constants.ArgsGoDir, env.Repo}, constants.ArgsGoBuild...)
				build = append(build, outputs[pkg], pkg)
				want = append(want, cmdline(constants.CmdGo, build...))
			}

			if !slices.Equal(sys.Ran, want) {
				t.Errorf("commands: expected: %#v, got: %#v", want, sys.Ran)
			}

			b, err := os.ReadFile(d.chezmoiConfig())
			if written := err == nil && string(b) == fmt.Sprintf(constants.ChezmoiConfig, env.Repo); written != tc.wantSettings {
				t.Errorf("chezmoi settings written: expected: %#v, got: %#v", tc.wantSettings, written)
			}
		})
	}
}

func TestDisplayModeIsRebuiltWhenSourcesChange(t *testing.T) {
	tests := map[string]struct {
		built     bool
		sourceAge time.Duration // how long before the build the source changed
		wantDone  bool
	}{
		"not built yet": {
			wantDone: false,
		},
		"built after the last change": {
			built:     true,
			sourceAge: time.Hour,
			wantDone:  true,
		},
		"a source changed after the build": {
			built:     true,
			sourceAge: -time.Hour,
			wantDone:  false,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			d := Dotfiles{newEnv(t, &systemtest.Fake{}, configRepo)}
			source := filepath.Join(d.Repo, constants.GoSources[0])
			write(t, source, "module x")

			if tc.built {
				write(t, d.displayMode(), "binary")

				buildTime := time.Now()
				changed := buildTime.Add(-tc.sourceAge)

				if err := os.Chtimes(d.displayMode(), buildTime, buildTime); err != nil {
					t.Fatal(err)
				}

				if err := os.Chtimes(source, changed, changed); err != nil {
					t.Fatal(err)
				}
			}

			items := withIDs(mustPlan(t, d), []string{constants.ItemDisplayMode})
			if len(items) != 1 {
				t.Fatalf("expected one display-mode item, got: %#v", items)
			}

			if items[0].Done != tc.wantDone {
				t.Errorf("done: expected: %#v, got: %#v", tc.wantDone, items[0].Done)
			}
		})
	}
}
