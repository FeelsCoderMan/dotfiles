// Package installer runs setup steps in three phases: check everything,
// show the plan, apply it. A step only ever applies the items it planned,
// so what the user approves is exactly what runs.
package installer

import (
	"context"
	"fmt"
	"io"
	"strings"

	"dotfiles/internal/constants"
	"dotfiles/internal/printer"
)

// Step is one part of the setup, such as installing packages.
type Step interface {
	// Name is how the user selects the step on the command line.
	Name() string
	// Check reports every problem it finds. It changes nothing.
	Check(ctx context.Context) []Problem
	// Plan lists what the step would install or change, including items
	// that are already in place (Done).
	Plan(ctx context.Context) ([]Item, error)
	// Apply carries out the given items, which are the not-Done items from
	// this step's own Plan.
	Apply(ctx context.Context, pending []Item) error
}

// Item is one thing a step installs or changes.
type Item struct {
	ID    string // set by the step, so Apply knows which item this is
	Group string // heading the item is shown under
	Name  string
	From  string // where it comes from, e.g. a URL or a repo
	To    string // where it goes, e.g. a folder
	Done  bool   // already in place; shown, then skipped
}

// Problem is something Check found. Errors stop the install; warnings don't.
type Problem struct {
	Message string
	Warning bool
}

// Errorf returns an error Problem.
func Errorf(format string, a ...any) Problem {
	return Problem{Message: fmt.Sprintf(format, a...)}
}

// Warnf returns a warning Problem.
func Warnf(format string, a ...any) Problem {
	return Problem{Message: fmt.Sprintf(format, a...), Warning: true}
}

// Report collects the problems from every step.
type Report struct {
	Errors   []string
	Warnings []string
}

// OK reports whether nothing blocks the install.
func (r Report) OK() bool {
	return len(r.Errors) == 0
}

// Installer runs a fixed list of steps in order.
type Installer struct {
	steps []Step
}

// New returns an Installer for the given steps, run in the order given.
func New(steps ...Step) *Installer {
	return &Installer{steps: steps}
}

// Check runs every step's Check and returns all problems together.
func (in *Installer) Check(ctx context.Context) Report {
	var r Report

	for _, s := range in.steps {
		for _, p := range s.Check(ctx) {
			if p.Warning {
				r.Warnings = append(r.Warnings, p.Message)
			} else {
				r.Errors = append(r.Errors, p.Message)
			}
		}
	}

	return r
}

// Plan asks every step what it would do.
func (in *Installer) Plan(ctx context.Context) (Plan, error) {
	var p Plan

	for _, s := range in.steps {
		items, err := s.Plan(ctx)
		if err != nil {
			return Plan{}, fmt.Errorf(constants.ErrPlanFmt, s.Name(), err)
		}

		p.steps = append(p.steps, stepPlan{step: s, items: items})
	}

	return p, nil
}

// Apply hands each step its pending items, in step order, and stops at the
// first failure. It writes each step's name to log before running it.
func (in *Installer) Apply(ctx context.Context, p Plan, log io.Writer) error {
	out := printer.New(log)

	for _, sp := range p.steps {
		pending := sp.pending()
		if len(pending) == 0 {
			continue
		}

		out.Printf(constants.PlanStepFmt, sp.step.Name())

		if err := out.Err(); err != nil {
			return err
		}

		if err := sp.step.Apply(ctx, pending); err != nil {
			return fmt.Errorf(constants.ErrWrapFmt, sp.step.Name(), err)
		}
	}

	return nil
}

// Plan is what the steps would do. Make one with Installer.Plan.
type Plan struct {
	steps []stepPlan
}

type stepPlan struct {
	step  Step
	items []Item
}

func (sp stepPlan) pending() []Item {
	var out []Item

	for _, it := range sp.items {
		if !it.Done {
			out = append(out, it)
		}
	}

	return out
}

// Pending counts the items that would be installed or changed.
func (p Plan) Pending() int {
	n := 0

	for _, sp := range p.steps {
		n += len(sp.pending())
	}

	return n
}

// Render writes the plan grouped by heading: each pending item with where it
// comes from and where it goes, then the items already in place on one line.
// It returns the first write error.
func (p Plan) Render(w io.Writer) error {
	type group struct {
		name    string
		pending []Item
		done    []string
	}

	var groups []*group
	index := map[string]*group{}

	for _, sp := range p.steps {
		for _, it := range sp.items {
			g, ok := index[it.Group]
			if !ok {
				g = &group{name: it.Group}
				index[it.Group] = g
				groups = append(groups, g)
			}

			if it.Done {
				g.done = append(g.done, it.Name)
			} else {
				g.pending = append(g.pending, it)
			}
		}
	}

	out := printer.New(w)

	for _, g := range groups {
		out.Printf(constants.PlanGroupFmt, g.name)

		for _, it := range g.pending {
			if it.From == "" {
				out.Printf(constants.PlanItemFmt, it.Name)
			} else {
				out.Printf(constants.PlanItemFromFmt, constants.PlanNameWidth, it.Name, it.From)
			}

			if it.To != "" {
				out.Printf(constants.PlanItemToFmt, constants.PlanNameWidth, "", it.To)
			}
		}

		if len(g.done) > 0 {
			out.Println(wrapList(constants.PlanSkippedLabel, g.done, constants.PlanWidth))
		}
	}

	return out.Err()
}

// wrapList writes label followed by the names, comma-separated, breaking
// lines only between names so no name is split.
func wrapList(label string, names []string, width int) string {
	var b strings.Builder
	line := constants.PlanIndent + label

	for i, n := range names {
		if i < len(names)-1 {
			n += constants.PlanListComma
		}

		if len(line)+1+len(n) > width && strings.TrimSpace(line) != strings.TrimSpace(label) {
			b.WriteString(line + constants.Newline)
			line = constants.PlanWrapIndent + n

			continue
		}

		if !strings.HasSuffix(line, constants.Space) {
			line += constants.Space
		}

		line += n
	}

	b.WriteString(line)

	return b.String()
}
