package filter

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/x/ansi"
)

func TestMatchedRanges(t *testing.T) {
	for name, tt := range map[string]struct {
		in  []int
		out [][2]int
	}{
		"empty": {
			in:  []int{},
			out: [][2]int{},
		},
		"one char": {
			in:  []int{1},
			out: [][2]int{{1, 1}},
		},
		"2 char range": {
			in:  []int{1, 2},
			out: [][2]int{{1, 2}},
		},
		"multiple char range": {
			in:  []int{1, 2, 3, 4, 5, 6},
			out: [][2]int{{1, 6}},
		},
		"multiple char ranges": {
			in:  []int{1, 2, 3, 5, 6, 10, 11, 12, 13, 23, 24, 40, 42, 43, 45, 52},
			out: [][2]int{{1, 3}, {5, 6}, {10, 13}, {23, 24}, {40, 40}, {42, 43}, {45, 45}, {52, 52}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			match := matchedRanges(tt.in)
			if !reflect.DeepEqual(match, tt.out) {
				t.Errorf("expected %v, got %v", tt.out, match)
			}
		})
	}
}

func TestByteToChar(t *testing.T) {
	stStr := "\x1b[90m\ue615\x1b[39m \x1b[3m\x1b[32mDow\x1b[0m\x1b[90m\x1b[39m\x1b[3wnloads"
	str := " Downloads"
	rng := [2]int{4, 7}
	expect := "Dow"

	if got := str[rng[0]:rng[1]]; got != expect {
		t.Errorf("expected %q, got %q", expect, got)
	}

	start, stop := bytePosToVisibleCharPos(str, rng)
	if got := ansi.Strip(ansi.Cut(stStr, start, stop)); got != expect {
		t.Errorf("expected %+q, got %+q", expect, got)
	}
}

func TestFilterSelectionCountView(t *testing.T) {
	for name, tt := range map[string]struct {
		limit             int
		numSelected       int
		numFilteringItems int
		contains          string
		isEmpty           bool
	}{
		"single select - limit 1": {
			limit:             1,
			numSelected:       0,
			numFilteringItems: 5,
			isEmpty:           true,
		},
		"multi select with limit - none selected": {
			limit:             3,
			numSelected:       0,
			numFilteringItems: 5,
			contains:          "0/3 selected",
		},
		"multi select with limit - some selected": {
			limit:             3,
			numSelected:       2,
			numFilteringItems: 5,
			contains:          "2/3 selected",
		},
		"multi select with limit - all selected": {
			limit:             3,
			numSelected:       3,
			numFilteringItems: 5,
			contains:          "3/3 selected",
		},
		"no limit - none selected": {
			limit:             5,
			numSelected:       0,
			numFilteringItems: 5,
			contains:          "0 selected",
		},
		"no limit - some selected": {
			limit:             5,
			numSelected:       3,
			numFilteringItems: 5,
			contains:          "3 selected",
		},
		"no limit - all selected": {
			limit:             5,
			numSelected:       5,
			numFilteringItems: 5,
			contains:          "5 selected",
		},
	} {
		t.Run(name, func(t *testing.T) {
			filteringChoices := make([]string, tt.numFilteringItems)
			for i := range filteringChoices {
				filteringChoices[i] = string(rune('A' + i))
			}

			m := model{
				limit:             tt.limit,
				numSelected:       tt.numSelected,
				filteringChoices:  filteringChoices,
				help:              help.New(),
			}

			result := m.selectionCountView()

			if tt.isEmpty {
				if result != "" {
					t.Errorf("expected empty string, got %q", result)
				}
				return
			}

			if !strings.Contains(result, tt.contains) {
				t.Errorf("expected result to contain %q, got %q", tt.contains, result)
			}
		})
	}
}
