// Package progress provides a shell script interface for rendering progress bars.
//
// It reads progress values from stdin and renders a horizontal progress bar.
//
// For example:
//
//	$ for i in {0..100}; do echo $i; sleep 0.1; done | gum progress --total 100
//
// The progress bar will update as values are received.
package progress

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

const (
	barChar   = "█"
	emptyChar = "░"
	leftChar  = "▌"
	rightChar = "▐"
)

type model struct {
	options     Options
	isTTY       bool
	barStyle    lipgloss.Style
	emptyStyle  lipgloss.Style
	borderStyle lipgloss.Style
}

func newModel(options Options) model {
	return model{
		options:     options,
		isTTY:       term.IsTerminal(os.Stderr.Fd()),
		barStyle:    options.BarStyle.ToLipgloss(),
		emptyStyle:  options.EmptyStyle.ToLipgloss(),
		borderStyle: options.BorderStyle.ToLipgloss(),
	}
}

func (m model) calculateProgress(current int) (int, float64) {
	var percentage float64
	var filledWidth int

	if m.options.Total <= 0 {
		return 0, 0
	}

	if current >= m.options.Total {
		percentage = 1.0
		filledWidth = m.options.Width
	} else if current < 0 {
		percentage = 0
		filledWidth = 0
	} else {
		percentage = float64(current) / float64(m.options.Total)
		filledWidth = int(percentage * float64(m.options.Width))
	}

	return filledWidth, percentage
}

func (m model) render(current int) string {
	filledWidth, percentage := m.calculateProgress(current)
	emptyWidth := m.options.Width - filledWidth

	bar := m.borderStyle.Render(leftChar)
	if filledWidth > 0 {
		bar += m.barStyle.Render(strings.Repeat(barChar, filledWidth))
	}
	if emptyWidth > 0 {
		bar += m.emptyStyle.Render(strings.Repeat(emptyChar, emptyWidth))
	}
	bar += m.borderStyle.Render(rightChar)

	var suffix string
	if m.options.ShowCounts && m.options.ShowPercent {
		suffix = fmt.Sprintf(" %d/%d %3.0f%%", current, m.options.Total, percentage*100)
	} else if m.options.ShowCounts {
		suffix = fmt.Sprintf(" %d/%d", current, m.options.Total)
	} else if m.options.ShowPercent {
		suffix = fmt.Sprintf(" %3.0f%%", percentage*100)
	}

	return bar + suffix
}

func (m model) renderNoTTY(current int) string {
	_, percentage := m.calculateProgress(current)
	return fmt.Sprintf("%3.0f%%", percentage*100)
}

type ProgressReader struct {
	reader       io.Reader
	pendingValue *int
}

func NewProgressReader(r io.Reader) *ProgressReader {
	return &ProgressReader{
		reader: r,
	}
}

func (pr *ProgressReader) ReadProgress() (int, error) {
	var builder strings.Builder
	var singleByte [1]byte

	for {
		if pr.pendingValue != nil {
			val := *pr.pendingValue
			pr.pendingValue = nil
			return val, io.EOF
		}

		n, err := pr.reader.Read(singleByte[:])
		if err != nil {
			if err == io.EOF {
				if builder.Len() > 0 {
					str := strings.TrimSpace(builder.String())
					builder.Reset()
					if str != "" {
						val, parseErr := strconv.Atoi(str)
						if parseErr == nil {
							pr.pendingValue = new(int)
							*pr.pendingValue = 0
							return val, nil
						}
					}
				}
				return 0, io.EOF
			}
			return 0, err
		}

		if n > 0 {
			b := singleByte[0]
			if b == '\n' || b == '\r' {
				if builder.Len() > 0 {
					return pr.parseAndClearBuilder(&builder)
				}
			} else {
				builder.WriteByte(b)
			}
		}
	}
}

func (pr *ProgressReader) parseAndClearBuilder(builder *strings.Builder) (int, error) {
	str := strings.TrimSpace(builder.String())
	builder.Reset()
	if str == "" {
		return 0, nil
	}
	val, err := strconv.Atoi(str)
	if err != nil {
		return 0, nil
	}
	return val, nil
}
