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

		if err == nil {
			if m.isTTY {
				if !firstRender {
					fmt.Fprint(os.Stderr, "\r")
				}
				fmt.Fprint(os.Stderr, m.render(current))
			} else {
				if !firstRender {
					fmt.Fprint(os.Stdout, "\r")
				}
				fmt.Fprint(os.Stdout, m.render(current))
			}
			firstRender = false
			continue
		}

		if err == io.EOF {
			break
		}

		return fmt.Errorf("failed to read progress: %w", err)
	}

	if firstRender {
		return nil
	}

	if m.isTTY {
		fmt.Fprintln(os.Stderr)
	} else {
		fmt.Fprintln(os.Stdout)
	}

	return nil
}
