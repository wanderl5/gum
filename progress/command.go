package progress

import (
	"fmt"
	"io"
	"os"
)

// Run provides a shell script interface for rendering progress bars.
// It reads progress values from stdin and renders a horizontal progress bar.
func (o Options) Run() error {
	m := newModel(o)
	reader := NewProgressReader(os.Stdin)

	firstRender := true
	for {
		current, err := reader.ReadProgress()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read progress: %w", err)
		}

		if m.isTTY {
			if !firstRender {
				fmt.Fprint(os.Stderr, "\r")
			}
			fmt.Fprint(os.Stderr, m.render(current))
			firstRender = false
		} else {
			fmt.Fprintln(os.Stdout, m.renderNoTTY(current))
		}
	}

	if m.isTTY {
		fmt.Fprintln(os.Stderr)
	}

	return nil
}
