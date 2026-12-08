// Package system is the seam between the installer and the machine: every
// command it runs and every URL it touches goes through System. Exec is the
// real adapter; tests use systemtest.Fake.
package system

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"dotfiles/internal/constants"
)

// System runs commands and reaches the network.
type System interface {
	// Run runs a command attached to the terminal, so sudo can ask for a
	// password and the user sees progress.
	Run(ctx context.Context, name string, args ...string) error
	// Output runs a command without input and returns its stdout. A non-zero
	// exit is an error.
	Output(ctx context.Context, name string, args ...string) (string, error)
	// Filter runs a command with input on its stdin and returns its stdout.
	// A non-zero exit is an error.
	Filter(ctx context.Context, input, name string, args ...string) (string, error)
	// Start starts a command in its own session and doesn't wait for it, so
	// it keeps running after this program exits.
	Start(name string, args ...string) error
	// LookPath returns the full path of a command on PATH.
	LookPath(name string) (string, error)
	// Status returns the HTTP status of url after redirects, without
	// downloading the body.
	Status(ctx context.Context, url string) (int, error)
	// Fetch downloads url. The caller closes the body.
	Fetch(ctx context.Context, url string) (io.ReadCloser, error)
}

// Exec is the real System.
type Exec struct {
	Client *http.Client
}

// NewExec returns an Exec with sensible network timeouts.
func NewExec() *Exec {
	return &Exec{Client: &http.Client{Timeout: 10 * time.Minute}}
}

func (e *Exec) Run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf(constants.ErrCommandFmt, name, strings.Join(args, constants.Space), err)
	}

	return nil
}

func (e *Exec) Output(ctx context.Context, name string, args ...string) (string, error) {
	// No stdin: a command that would stop to ask a question fails instead.
	out, err := exec.CommandContext(ctx, name, args...).Output()
	return string(out), err
}

func (e *Exec) Filter(ctx context.Context, input, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.Output()

	return string(out), err
}

func (e *Exec) Start(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf(constants.ErrWrapFmt, name, err)
	}

	return cmd.Process.Release()
}

func (e *Exec) LookPath(name string) (string, error) {
	return exec.LookPath(name)
}

// Args returns a new argument list: base followed by extra. base is never
// changed, so shared argument lists in constants stay intact.
func Args(base []string, extra ...string) []string {
	return append(slices.Clone(base), extra...)
}

// ExitCode returns the exit code inside err, if err came from a command that
// ran and exited unsuccessfully.
func ExitCode(err error) (int, bool) {
	var coded interface {
		ExitCode() int
	}

	if errors.As(err, &coded) {
		return coded.ExitCode(), true
	}

	return 0, false
}

func (e *Exec) Status(ctx context.Context, url string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return 0, err
	}

	resp, err := e.Client.Do(req)
	if err != nil {
		return 0, err
	}

	return resp.StatusCode, resp.Body.Close()
}

func (e *Exec) Fetch(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := e.Client.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.Join(fmt.Errorf(constants.ErrDownloadFmt, url, resp.StatusCode), resp.Body.Close())
	}

	return resp.Body, nil
}
