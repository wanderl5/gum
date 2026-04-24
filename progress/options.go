package progress

import (
	"github.com/charmbracelet/gum/style"
)

type Options struct {
	Total        int           `help:"Total number of items" short:"t" default:"100" env:"GUM_PROGRESS_TOTAL"`
	Width        int           `help:"Width of the progress bar" short:"w" default:"40" env:"GUM_PROGRESS_WIDTH"`
	ShowPercent  bool          `help:"Show percentage" default:"true" negatable:"" env:"GUM_PROGRESS_SHOW_PERCENT"`
	ShowCounts   bool          `help:"Show counts (current/total)" default:"true" negatable:"" env:"GUM_PROGRESS_SHOW_COUNTS"`
	BarStyle     style.Styles  `embed:"" prefix:"bar." help:"Style of the filled progress bar" set:"defaultForeground=212" envprefix:"GUM_PROGRESS_BAR_"`
	EmptyStyle   style.Styles  `embed:"" prefix:"empty." help:"Style of the empty progress bar" set:"defaultForeground=237" envprefix:"GUM_PROGRESS_EMPTY_"`
	BorderStyle  style.Styles  `embed:"" prefix:"border." help:"Style of the border characters" set:"defaultForeground=212" envprefix:"GUM_PROGRESS_BORDER_"`
}
