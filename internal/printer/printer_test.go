package printer

import (
	"errors"
	"strings"
	"testing"
)

var errFull = errors.New("disk full")

// limitedWriter accepts the first n writes, then fails every later one.
type limitedWriter struct {
	n      int
	writes int
	out    strings.Builder
}

func (w *limitedWriter) Write(b []byte) (int, error) {
	w.writes++

	if w.writes > w.n {
		return 0, errFull
	}

	return w.out.Write(b)
}

func TestPrinter(t *testing.T) {
	tests := map[string]struct {
		okWrites   int
		wantOut    string
		wantErr    error
		wantWrites int
	}{
		"every write succeeds": {
			okWrites:   3,
			wantOut:    "a=1\nb\nc3\n",
			wantWrites: 3,
		},
		"first write fails": {
			okWrites:   0,
			wantErr:    errFull,
			wantWrites: 1,
		},
		"later writes are skipped after a failure": {
			okWrites:   1,
			wantOut:    "a=1\n",
			wantErr:    errFull,
			wantWrites: 2,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			w := &limitedWriter{n: tc.okWrites}
			p := New(w)
			p.Printf("%s=%d\n", "a", 1)
			p.Println("b")
			p.Printf("c%d\n", 3)

			if got := w.out.String(); got != tc.wantOut {
				t.Errorf("output: expected: %#v, got: %#v", tc.wantOut, got)
			}

			if got := p.Err(); !errors.Is(got, tc.wantErr) {
				t.Errorf("error: expected: %#v, got: %#v", tc.wantErr, got)
			}

			if w.writes != tc.wantWrites {
				t.Errorf("writes: expected: %#v, got: %#v", tc.wantWrites, w.writes)
			}
		})
	}
}
