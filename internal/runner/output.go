package runner

import (
	"bytes"
	"fmt"
	"io"
	"sync"

	"github.com/fatih/color"
)

// prefixColors is the ordered palette used to assign colors to project prefixes.
// Colors cycle when there are more projects than entries.
var prefixColors = []*color.Color{
	color.New(color.FgCyan, color.Bold),
	color.New(color.FgGreen, color.Bold),
	color.New(color.FgYellow, color.Bold),
	color.New(color.FgMagenta, color.Bold),
	color.New(color.FgBlue, color.Bold),
	color.New(color.FgRed, color.Bold),
	color.New(color.FgHiCyan, color.Bold),
	color.New(color.FgHiGreen, color.Bold),
}

// colorFor returns a deterministic color for the given index.
func colorFor(i int) *color.Color {
	return prefixColors[i%len(prefixColors)]
}

// prefixWriter is an io.Writer that prepends a colored label to every line.
// Lines are buffered until their newline arrives, so a line written in several
// chunks gets one prefix; Flush prints a final unterminated line. It is safe to
// use from multiple goroutines (output and buffer are guarded by mu).
type prefixWriter struct {
	mu      *sync.Mutex
	out     io.Writer
	prefix  string
	pending []byte // start of a line whose newline has not arrived yet
}

// newPrefixWriter creates a prefixWriter with a label formatted as "[label] ".
// The label is rendered in the given color.
func newPrefixWriter(out io.Writer, mu *sync.Mutex, label string, c *color.Color) *prefixWriter {
	colored := c.Sprintf("[%s]", label)
	return &prefixWriter{
		mu:     mu,
		out:    out,
		prefix: colored + " ",
	}
}

// Write prints each complete line in p with the prefix and keeps a trailing
// partial line until a later Write (or Flush) completes it.
func (pw *prefixWriter) Write(p []byte) (int, error) {
	pw.mu.Lock()
	defer pw.mu.Unlock()

	data := append(pw.pending, p...)
	pw.pending = nil
	for {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		if err := pw.writeLine(data[:i]); err != nil {
			return len(p), err
		}
		data = data[i+1:]
	}
	pw.pending = bytes.Clone(data)
	return len(p), nil
}

// Flush prints a buffered line that never got its newline.
func (pw *prefixWriter) Flush() error {
	pw.mu.Lock()
	defer pw.mu.Unlock()

	if len(pw.pending) == 0 {
		return nil
	}
	line := pw.pending
	pw.pending = nil
	return pw.writeLine(line)
}

// writeLine prints one prefixed line; mu must be held.
func (pw *prefixWriter) writeLine(line []byte) error {
	_, err := fmt.Fprintf(pw.out, "%s%s\n", pw.prefix, line)
	return err
}
