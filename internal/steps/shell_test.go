package steps

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"dotfiles/internal/constants"
	"dotfiles/internal/system"
	"dotfiles/internal/system/systemtest"
)

const fontFile = "JetBrainsMonoNerdFont-Regular.ttf"

func fontZip(t *testing.T, files map[string]string) []byte {
	t.Helper()

	var buf bytes.Buffer

	zw := zip.NewWriter(&buf)

	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func TestShellCheck(t *testing.T) {
	tests := map[string]struct {
		statuses map[string]int
		wantErrs []string
	}{
		"every download is reachable": {
			statuses: map[string]int{
				constants.OhMyZshRepo:         http.StatusOK,
				constants.AutosuggestionsRepo: http.StatusOK,
				constants.NerdFontURL:         http.StatusOK,
			},
		},
		"a moved download and an unreachable one": {
			statuses: map[string]int{
				constants.OhMyZshRepo:         http.StatusOK,
				constants.AutosuggestionsRepo: http.StatusNotFound,
			},
			wantErrs: []string{
				fmt.Sprintf(constants.MsgDownloadFmt, constants.AutosuggestionsRepo, http.StatusNotFound),
				fmt.Sprintf(constants.MsgUnreachableFmt, constants.NerdFontURL, systemtest.ErrUnreachable),
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			s := Shell{newEnv(t, &systemtest.Fake{Statuses: tc.statuses}, nil)}
			errs, _ := messages(s.Check(ctx))

			if !slices.Equal(errs, tc.wantErrs) {
				t.Errorf("errors: expected: %#v, got: %#v", tc.wantErrs, errs)
			}
		})
	}
}

func TestShellPlan(t *testing.T) {
	everything := []string{constants.NameOhMyZsh, constants.NameAutosuggestions, constants.NameFont, constants.NameLoginShell}

	tests := map[string]struct {
		installed   []string // paths under $HOME that already exist
		loginShell  string   // "" means the passwd lookup fails
		wantPending []string
	}{
		"fresh machine": {
			wantPending: everything,
		},
		"bash is still the login shell": {
			loginShell:  "/bin/bash",
			wantPending: everything,
		},
		"oh-my-zsh and zsh in place": {
			installed:   []string{constants.OhMyZshPath},
			loginShell:  "/usr/bin/zsh",
			wantPending: []string{constants.NameAutosuggestions, constants.NameFont},
		},
		"everything in place": {
			installed:  []string{constants.OhMyZshPath, constants.AutosuggestionsPath, constants.FontPath},
			loginShell: "/usr/bin/zsh",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			sys := &systemtest.Fake{}

			if tc.loginShell != "" {
				getent := cmdline(constants.CmdGetent, system.Args(constants.ArgsGetentPasswd, "alice")...)
				sys.Outputs = map[string]string{getent: "alice:x:1000:1000::/home/alice:" + tc.loginShell + "\n"}
			}

			env := newEnv(t, sys, nil)

			for _, p := range tc.installed {
				mkdir(t, filepath.Join(env.Home, p))
			}

			if got := names(pendingOf(mustPlan(t, Shell{env}))); !slices.Equal(got, tc.wantPending) {
				t.Errorf("pending: expected: %#v, got: %#v", tc.wantPending, got)
			}
		})
	}
}

func TestShellApply(t *testing.T) {
	tests := map[string]struct {
		pending  []string // item IDs to apply
		font     map[string]string
		wantRan  func(s Shell) []string
		wantErr  bool
		wantFont bool // the font file is unpacked
	}{
		"installs everything pending": {
			pending:  []string{constants.ItemOhMyZsh, constants.ItemAutosuggestions, constants.ItemFont, constants.ItemLoginShell},
			font:     map[string]string{fontFile: "font", "OFL.txt": "license"},
			wantRan:  allShellCommands,
			wantFont: true,
		},
		"refuses zip entries outside the font folder": {
			pending: []string{constants.ItemFont},
			font:    map[string]string{"../../evil.sh": "x"},
			wantRan: noCommands,
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			sys := &systemtest.Fake{
				Paths: map[string]string{constants.CmdZsh: "/usr/bin/zsh"},
				Files: map[string][]byte{constants.NerdFontURL: fontZip(t, tc.font)},
			}

			s := Shell{newEnv(t, sys, nil)}

			err := s.Apply(ctx, withIDs(mustPlan(t, s), tc.pending))

			if (err != nil) != tc.wantErr {
				t.Fatalf("error: expected one: %#v, got: %#v", tc.wantErr, err)
			}

			if want := tc.wantRan(s); !slices.Equal(sys.Ran, want) {
				t.Errorf("commands: expected: %#v, got: %#v", want, sys.Ran)
			}

			b, err := os.ReadFile(filepath.Join(s.fontDir(), fontFile))
			if unpacked := err == nil && string(b) == "font"; unpacked != tc.wantFont {
				t.Errorf("font unpacked: expected: %#v, got: %#v", tc.wantFont, unpacked)
			}

			if !tc.wantFont && exists(s.fontDir()) {
				t.Errorf("expected no font folder, got: %#v", s.fontDir())
			}
		})
	}
}

func allShellCommands(s Shell) []string {
	return []string{
		cmdline(constants.CmdGit, system.Args(constants.ArgsGitClone, constants.OhMyZshRepo, s.ohMyZshDir())...),
		cmdline(constants.CmdGit, system.Args(constants.ArgsGitClone, constants.AutosuggestionsRepo, s.pluginDir())...),
		cmdline(constants.CmdFcCache, constants.ArgsFcCache...),
		cmdline(constants.CmdChsh, system.Args(constants.ArgsChshShell, "/usr/bin/zsh")...),
	}
}

func noCommands(Shell) []string {
	return nil
}
