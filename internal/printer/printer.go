// Package printer writes formatted text and keeps the first write error, so
// code that prints many lines checks for failure once, at the end.
package printer

import (
	"fmt"
	"io"
)

// Printer writes to an io.Writer. After a write fails, later writes are
// skipped and Err returns the failure.
type Printer struct {
	w   io.Writer
	err error
}

// New returns a Printer that writes to w.
func New(w io.Writer) *Printer {
	return &Printer{w: w}
}

// Printf writes like fmt.Fprintf.
func (p *Printer) Printf(format string, a ...any) {
	if p.err != nil {
		return
	}

	_, p.err = fmt.Fprintf(p.w, format, a...)
}

// Println writes like fmt.Fprintln.
func (p *Printer) Println(a ...any) {
	if p.err != nil {
		return
	}

	_, p.err = fmt.Fprintln(p.w, a...)
}

// Err returns the first write error, or nil.
func (p *Printer) Err() error {
	return p.err
}
