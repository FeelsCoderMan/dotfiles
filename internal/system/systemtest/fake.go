// Package systemtest provides a fake system.System for tests.
package systemtest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"dotfiles/internal/system"
)

// ErrUnreachable is what Status returns for a URL that isn't set up.
var ErrUnreachable = errors.New("fake: network unreachable")

// Fake must keep satisfying the interface it stands in for.
var _ system.System = (*Fake)(nil)

// Fake is an in-memory system.System for tests. Commands and URLs not set up return
// errors, so a test notices anything unexpected.
type Fake struct {
	// Outputs maps a full command line ("rpm -q --quiet zsh") to its stdout.
	// A missing entry means the command fails.
	Outputs map[string]string
	// Paths maps command names to the path LookPath returns.
	Paths map[string]string
	// Statuses maps URLs to HTTP status codes.
	Statuses map[string]int
	// Files maps URLs to the bytes Fetch returns.
	Files map[string][]byte
	// RunErr, when set, is returned by Run for that command line.
	RunErr map[string]error
	// StartErr, when set, is returned by Start for that command line.
	StartErr map[string]error

	// Ran records every Run call as a command line, in order.
	Ran []string
	// Started records every Start call as a command line, in order.
	Started []string
	// Inputs records the input of every Filter call, keyed by command line.
	Inputs map[string]string
}

// ExitError is what a fake command returns when it fails: like a real
// command that exited with status 1.
type ExitError struct {
	Line string
}

func (e ExitError) Error() string {
	return fmt.Sprintf("fake: %q exited 1", e.Line)
}

func (e ExitError) ExitCode() int {
	return 1
}

func line(name string, args []string) string {
	return strings.TrimSpace(name + " " + strings.Join(args, " "))
}

func (f *Fake) Run(_ context.Context, name string, args ...string) error {
	l := line(name, args)
	f.Ran = append(f.Ran, l)

	return f.RunErr[l]
}

func (f *Fake) Output(_ context.Context, name string, args ...string) (string, error) {
	out, ok := f.Outputs[line(name, args)]
	if !ok {
		return "", ExitError{Line: line(name, args)}
	}

	return out, nil
}

// Filter records input and answers like Output.
func (f *Fake) Filter(ctx context.Context, input, name string, args ...string) (string, error) {
	if f.Inputs == nil {
		f.Inputs = map[string]string{}
	}

	f.Inputs[line(name, args)] = input

	return f.Output(ctx, name, args...)
}

func (f *Fake) Start(name string, args ...string) error {
	l := line(name, args)
	f.Started = append(f.Started, l)

	return f.StartErr[l]
}

func (f *Fake) LookPath(name string) (string, error) {
	if p, ok := f.Paths[name]; ok {
		return p, nil
	}

	return "", exec.ErrNotFound
}

func (f *Fake) Status(_ context.Context, url string) (int, error) {
	if s, ok := f.Statuses[url]; ok {
		return s, nil
	}

	return 0, ErrUnreachable
}

func (f *Fake) Fetch(_ context.Context, url string) (io.ReadCloser, error) {
	b, ok := f.Files[url]
	if !ok {
		return nil, fmt.Errorf("fake: %s not found", url)
	}

	return io.NopCloser(bytes.NewReader(b)), nil
}
