package filter

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"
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
		noLimit           bool
		numSelected       int
		numFilteringItems int
		contains          string
		isEmpty           bool
	}{
		"single select - limit 1": {
			limit:             1,
			noLimit:           false,
			numSelected:       0,
			numFilteringItems: 5,
			isEmpty:           true,
		},
		"multi select with limit - none selected": {
			limit:             3,
			noLimit:           false,
			numSelected:       0,
			numFilteringItems: 5,
			contains:          "0/3 selected",
		},
		"multi select with limit - some selected": {
			limit:             3,
			noLimit:           false,
			numSelected:       2,
			numFilteringItems: 5,
			contains:          "2/3 selected",
		},
		"multi select with limit - all selected": {
			limit:             3,
			noLimit:           false,
			numSelected:       3,
			numFilteringItems: 5,
			contains:          "3/3 selected",
		},
		"explicit limit equals item count - should show N/M": {
			limit:             5,
			noLimit:           false,
			numSelected:       2,
			numFilteringItems: 5,
			contains:          "2/5 selected",
		},
		"explicit limit greater than item count - should show N/M": {
			limit:             10,
			noLimit:           false,
			numSelected:       3,
			numFilteringItems: 5,
			contains:          "3/10 selected",
		},
		"no limit - none selected": {
			limit:             5,
			noLimit:           true,
			numSelected:       0,
			numFilteringItems: 5,
			contains:          "0 selected",
		},
		"no limit - some selected": {
			limit:             5,
			noLimit:           true,
			numSelected:       3,
			numFilteringItems: 5,
			contains:          "3 selected",
		},
		"no limit - all selected": {
			limit:             5,
			noLimit:           true,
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
				noLimit:           tt.noLimit,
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

func TestToggleSelection(t *testing.T) {
	for name, tt := range map[string]struct {
		initialSelected map[string]struct{}
		limit           int
		cursorItem      string
		expectedCount   int
		expectSelected  bool
	}{
		"select item when not selected": {
			initialSelected: map[string]struct{}{},
			limit:           3,
			cursorItem:      "A",
			expectedCount:   1,
			expectSelected:  true,
		},
		"deselect item when selected": {
			initialSelected: map[string]struct{}{"A": {}},
			limit:           3,
			cursorItem:      "A",
			expectedCount:   0,
			expectSelected:  false,
		},
		"cannot select beyond limit": {
			initialSelected: map[string]struct{}{"A": {}, "B": {}},
			limit:           2,
			cursorItem:      "C",
			expectedCount:   2,
			expectSelected:  false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			selected := make(map[string]struct{})
			for k, v := range tt.initialSelected {
				selected[k] = v
			}

			m := model{
				selected:    selected,
				limit:       tt.limit,
				numSelected: len(tt.initialSelected),
				matches: []fuzzy.Match{
					{Str: "A"},
					{Str: "B"},
					{Str: "C"},
				},
			}

			cursorIndex := -1
			for i, match := range m.matches {
				if match.Str == tt.cursorItem {
					cursorIndex = i
					break
				}
			}
			m.cursor = cursorIndex

			m.ToggleSelection()

			if m.numSelected != tt.expectedCount {
				t.Errorf("expected numSelected %d, got %d", tt.expectedCount, m.numSelected)
			}

			_, isSelected := m.selected[tt.cursorItem]
			if isSelected != tt.expectSelected {
				t.Errorf("expected selected=%v, got %v", tt.expectSelected, isSelected)
			}
		})
	}
}

func TestShouldToggleOnSpace(t *testing.T) {
	for name, tt := range map[string]struct {
		textinputFocused bool
		limit            int
		expected         bool
	}{
		"focused, limit 1 - should not toggle": {
			textinputFocused: true,
			limit:            1,
			expected:         false,
		},
		"focused, limit 3 - should not toggle (search box focused)": {
			textinputFocused: true,
			limit:            3,
			expected:         false,
		},
		"not focused, limit 1 - should not toggle (single select)": {
			textinputFocused: false,
			limit:            1,
			expected:         false,
		},
		"not focused, limit 3 - should toggle": {
			textinputFocused: false,
			limit:            3,
			expected:         true,
		},
		"not focused, no limit (limit=10, 5 items) - should toggle": {
			textinputFocused: false,
			limit:            10,
			expected:         true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			result := shouldToggleOnSpace(tt.textinputFocused, tt.limit)
			if result != tt.expected {
				t.Errorf("expected shouldToggleOnSpace(%v, %d) = %v, got %v",
					tt.textinputFocused, tt.limit, tt.expected, result)
			}
		})
	}
}

func TestJoinSelected(t *testing.T) {
	for name, tt := range map[string]struct {
		selected  map[string]struct{}
		delimiter string
	}{
		"empty selection, newline delimiter": {
			selected:  map[string]struct{}{},
			delimiter: "\n",
		},
		"single item, newline delimiter": {
			selected:  map[string]struct{}{"A": {}},
			delimiter: "\n",
		},
		"multiple items, newline delimiter": {
			selected:  map[string]struct{}{"A": {}, "B": {}, "C": {}},
			delimiter: "\n",
		},
		"multiple items, comma delimiter": {
			selected:  map[string]struct{}{"A": {}, "B": {}, "C": {}},
			delimiter: ",",
		},
		"multiple items, custom delimiter": {
			selected:  map[string]struct{}{"A": {}, "B": {}},
			delimiter: " | ",
		},
	} {
		t.Run(name, func(t *testing.T) {
			result := joinSelected(tt.selected, tt.delimiter)

			expectedParts := make([]string, 0, len(tt.selected))
			for k := range tt.selected {
				expectedParts = append(expectedParts, k)
			}

			resultParts := strings.Split(result, tt.delimiter)

			if len(resultParts) != len(tt.selected) {
				t.Errorf("expected %d items, got %d. result: %q",
					len(tt.selected), len(resultParts), result)
			}

			for _, part := range resultParts {
				if part != "" {
					if _, ok := tt.selected[part]; !ok {
						t.Errorf("unexpected item %q in result", part)
					}
				}
			}
		})
	}
}
