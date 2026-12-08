package steps

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dotfiles/internal/constants"
	"dotfiles/internal/installer"
	"dotfiles/internal/system/systemtest"
)

var ctx = context.Background()

// newEnv returns an Env with a temp home and a temp repo holding the given
// files (path → content).
func newEnv(t *testing.T, sys *systemtest.Fake, files map[string]string) Env {
	t.Helper()

	repo := t.TempDir()

	for p, c := range files {
		write(t, filepath.Join(repo, p), c)
	}

	return Env{Home: t.TempDir(), User: "alice", Repo: repo, Sys: sys}
}

func write(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

// messages splits problems into error and warning messages.
func messages(ps []installer.Problem) (errs, warns []string) {
	for _, p := range ps {
		if p.Warning {
			warns = append(warns, p.Message)
		} else {
			errs = append(errs, p.Message)
		}
	}

	return errs, warns
}

// cmdline joins a command and its arguments the way the fake records them.
func cmdline(name string, args ...string) string {
	return strings.Join(append([]string{name}, args...), " ")
}

// mustPlan returns the step's plan and fails the test if planning fails.
func mustPlan(t *testing.T, s installer.Step) []installer.Item {
	t.Helper()

	items, err := s.Plan(ctx)
	if err != nil {
		t.Fatalf("%s: plan: %v", s.Name(), err)
	}

	return items
}

func pendingOf(items []installer.Item) []installer.Item {
	var out []installer.Item

	for _, it := range items {
		if !it.Done {
			out = append(out, it)
		}
	}

	return out
}

func names(items []installer.Item) []string {
	var out []string

	for _, it := range items {
		out = append(out, it.Name)
	}

	return out
}

// withIDs returns the items whose ID is in ids.
func withIDs(items []installer.Item, ids []string) []installer.Item {
	var out []installer.Item

	for _, it := range items {
		if slices.Contains(ids, it.ID) {
			out = append(out, it)
		}
	}

	return out
}

func TestReadList(t *testing.T) {
	tests := map[string]struct {
		content string
		want    []string
	}{
		"one entry per line": {
			content: "zsh\nniri\n",
			want:    []string{"zsh", "niri"},
		},
		"comments and blank lines are skipped": {
			content: constants.ListComment + " shells\nzsh\n\n   \nniri  " + constants.ListComment + " the compositor\n",
			want:    []string{"zsh", "niri"},
		},
		"surrounding spaces are trimmed": {
			content: "  zsh\t\n",
			want:    []string{"zsh"},
		},
		"empty file": {
			content: "",
			want:    nil,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "list.txt")
			write(t, path, tc.content)

			got, err := readList(path)
			if err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("expected: %#v, got: %#v", tc.want, got)
			}
		})
	}
}

func TestTilde(t *testing.T) {
	tests := map[string]struct {
		path string
		want string
	}{
		"inside home":               {path: "/home/alice/.config/zsh", want: "~/.config/zsh"},
		"outside home":              {path: "/etc/zshenv", want: "/etc/zshenv"},
		"a folder sharing a prefix": {path: "/home/alicex/file", want: "/home/alicex/file"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tilde("/home/alice", tc.path); got != tc.want {
				t.Errorf("expected: %#v, got: %#v", tc.want, got)
			}
		})
	}
}
