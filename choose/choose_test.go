package choose

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/help"
)

func TestSelectionCountView(t *testing.T) {
	for name, tt := range map[string]struct {
		limit       int
		noLimit     bool
		numSelected int
		numItems    int
		contains    string
		isEmpty     bool
	}{
		"single select - limit 1": {
			limit:       1,
			noLimit:     false,
			numSelected: 0,
			numItems:    5,
			isEmpty:     true,
		},
		"multi select with limit - none selected": {
			limit:       3,
			noLimit:     false,
			numSelected: 0,
			numItems:    5,
			contains:    "0/3 selected",
		},
		"multi select with limit - some selected": {
			limit:       3,
			noLimit:     false,
			numSelected: 2,
			numItems:    5,
			contains:    "2/3 selected",
		},
		"multi select with limit - all selected": {
			limit:       3,
			noLimit:     false,
			numSelected: 3,
			numItems:    5,
			contains:    "3/3 selected",
		},
		"explicit limit equals item count - should show N/M": {
			limit:       5,
			noLimit:     false,
			numSelected: 2,
			numItems:    5,
			contains:    "2/5 selected",
		},
		"explicit limit greater than item count - should show N/M": {
			limit:       10,
			noLimit:     false,
			numSelected: 3,
			numItems:    5,
			contains:    "3/10 selected",
		},
		"no limit - none selected": {
			limit:       10,
			noLimit:     true,
			numSelected: 0,
			numItems:    5,
			contains:    "0 selected",
		},
		"no limit - some selected": {
			limit:       10,
			noLimit:     true,
			numSelected: 3,
			numItems:    5,
			contains:    "3 selected",
		},
		"no limit - all selected": {
			limit:       10,
			noLimit:     true,
			numSelected: 5,
			numItems:    5,
			contains:    "5 selected",
		},
	} {
		t.Run(name, func(t *testing.T) {
			items := make([]item, tt.numItems)
			for i := range items {
				items[i] = item{text: string(rune('A' + i))}
			}

			m := model{
				limit:       tt.limit,
				noLimit:     tt.noLimit,
				numSelected: tt.numSelected,
				items:       items,
				help:        help.New(),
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
