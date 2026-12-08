package installer

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"dotfiles/internal/constants"
)

var errBoom = errors.New("boom")

// stubStep is a Step with canned answers that records what Apply receives.
type stubStep struct {
	name     string
	problems []Problem
	items    []Item
	applyErr error
	applied  *[]string
}

func (s stubStep) Name() string {
	return s.name
}

func (s stubStep) Check(context.Context) []Problem {
	return s.problems
}

func (s stubStep) Plan(context.Context) ([]Item, error) {
	return s.items, nil
}

func (s stubStep) Apply(_ context.Context, pending []Item) error {
	for _, it := range pending {
		*s.applied = append(*s.applied, s.name+":"+it.Name)
	}

	return s.applyErr
}

// newInstaller builds an Installer from the stubs, all recording into
// applied.
func newInstaller(stubs []stubStep, applied *[]string) *Installer {
	steps := make([]Step, 0, len(stubs))

	for _, s := range stubs {
		s.applied = applied
		steps = append(steps, s)
	}

	return New(steps...)
}

func TestCheck(t *testing.T) {
	tests := map[string]struct {
		steps        []stubStep
		wantErrors   []string
		wantWarnings []string
		wantOK       bool
	}{
		"no problems": {
			steps:  []stubStep{{name: "a"}, {name: "b"}},
			wantOK: true,
		},
		"every problem from every step": {
			steps: []stubStep{
				{name: "a", problems: []Problem{Errorf("a1"), Warnf("a warn")}},
				{name: "b", problems: []Problem{Errorf("b1"), Errorf("b2")}},
			},
			wantErrors:   []string{"a1", "b1", "b2"},
			wantWarnings: []string{"a warn"},
		},
		"warnings alone don't block": {
			steps:        []stubStep{{name: "a", problems: []Problem{Warnf("w")}}},
			wantWarnings: []string{"w"},
			wantOK:       true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			r := newInstaller(tc.steps, nil).Check(context.Background())

			if !slices.Equal(r.Errors, tc.wantErrors) {
				t.Errorf("errors: expected: %#v, got: %#v", tc.wantErrors, r.Errors)
			}

			if !slices.Equal(r.Warnings, tc.wantWarnings) {
				t.Errorf("warnings: expected: %#v, got: %#v", tc.wantWarnings, r.Warnings)
			}

			if r.OK() != tc.wantOK {
				t.Errorf("OK: expected: %#v, got: %#v", tc.wantOK, r.OK())
			}
		})
	}
}

func TestApply(t *testing.T) {
	tests := map[string]struct {
		steps       []stubStep
		wantPending int
		wantApplied []string
		wantErr     error
		wantErrMsg  string
	}{
		"only pending items, in step order": {
			steps: []stubStep{
				{name: "a", items: []Item{{Name: "x"}, {Name: "y", Done: true}}},
				{name: "b", items: []Item{{Name: "z", Done: true}}}, // nothing pending: must not run
				{name: "c", items: []Item{{Name: "w"}}},
			},
			wantPending: 2,
			wantApplied: []string{"a:x", "c:w"},
		},
		"stops at the first failure and names the step": {
			steps: []stubStep{
				{name: "a", items: []Item{{Name: "x"}}, applyErr: errBoom},
				{name: "b", items: []Item{{Name: "y"}}},
			},
			wantPending: 2,
			wantApplied: []string{"a:x"},
			wantErr:     errBoom,
			wantErrMsg:  "a: boom",
		},
		"nothing pending runs nothing": {
			steps: []stubStep{
				{name: "a", items: []Item{{Name: "x", Done: true}}},
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var applied []string

			in := newInstaller(tc.steps, &applied)

			p, err := in.Plan(context.Background())
			if err != nil {
				t.Fatal(err)
			}

			if p.Pending() != tc.wantPending {
				t.Errorf("pending: expected: %#v, got: %#v", tc.wantPending, p.Pending())
			}

			err = in.Apply(context.Background(), p, io.Discard)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("error: expected: %#v, got: %#v", tc.wantErr, err)
			}

			if err != nil && err.Error() != tc.wantErrMsg {
				t.Errorf("error message: expected: %#v, got: %#v", tc.wantErrMsg, err.Error())
			}

			if !slices.Equal(applied, tc.wantApplied) {
				t.Errorf("applied: expected: %#v, got: %#v", tc.wantApplied, applied)
			}
		})
	}
}

func TestRender(t *testing.T) {
	tests := map[string]struct {
		items []Item
		want  []string // text that must appear, each on one line
	}{
		"source, destination and skipped items": {
			items: []Item{
				{Group: "Shell", Name: "oh-my-zsh", From: "https://example/omz.git", To: "~/.oh-my-zsh"},
				{Group: "Shell", Name: "font", Done: true},
				{Group: "Shell", Name: "plugin", Done: true},
			},
			want: []string{
				"Shell",
				"oh-my-zsh",
				"https://example/omz.git",
				"→ ~/.oh-my-zsh",
				constants.PlanSkippedLabel + "font, plugin",
			},
		},
		"long skipped lists wrap between names": {
			items: []Item{
				{Group: "g", Name: "oh-my-zsh", Done: true},
				{Group: "g", Name: "zsh-autosuggestions", Done: true},
				{Group: "g", Name: "JetBrainsMono Nerd Font", Done: true},
				{Group: "g", Name: "zsh as login shell", Done: true},
				{Group: "g", Name: "another long item name", Done: true},
			},
			want: []string{
				"JetBrainsMono Nerd Font",
				"zsh as login shell",
				"another long item name",
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			p, err := New(stubStep{name: "a", items: tc.items}).Plan(context.Background())
			if err != nil {
				t.Fatal(err)
			}

			var b strings.Builder

			if err := p.Render(&b); err != nil {
				t.Fatal(err)
			}

			lines := strings.Split(b.String(), "\n")

			for _, w := range tc.want {
				onOneLine := func(l string) bool {
					return strings.Contains(l, w)
				}

				if !slices.ContainsFunc(lines, onOneLine) {
					t.Errorf("expected a line with %#v, got:\n%s", w, b.String())
				}
			}

			for _, l := range lines {
				if len(l) > constants.PlanWidth || strings.HasSuffix(l, " ") {
					t.Errorf("expected lines of at most %d characters without trailing spaces, got: %#v", constants.PlanWidth, l)
				}
			}
		})
	}
}
