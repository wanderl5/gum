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

func TestJoinSelectedItems(t *testing.T) {
	for name, tt := range map[string]struct {
		items     []item
		options   map[string]string
		ordered   bool
		delimiter string
	}{
		"empty selection, newline delimiter": {
			items: []item{
				{text: "A", selected: false},
				{text: "B", selected: false},
			},
			options:   map[string]string{"A": "A", "B": "B"},
			ordered:   false,
			delimiter: "\n",
		},
		"single selected, newline delimiter": {
			items: []item{
				{text: "A", selected: true, order: 1},
				{text: "B", selected: false},
			},
			options:   map[string]string{"A": "A", "B": "B"},
			ordered:   false,
			delimiter: "\n",
		},
		"multiple selected, newline delimiter": {
			items: []item{
				{text: "A", selected: true, order: 1},
				{text: "B", selected: true, order: 2},
				{text: "C", selected: false},
			},
			options:   map[string]string{"A": "A", "B": "B", "C": "C"},
			ordered:   false,
			delimiter: "\n",
		},
		"multiple selected, comma delimiter": {
			items: []item{
				{text: "A", selected: true, order: 1},
				{text: "B", selected: true, order: 2},
			},
			options:   map[string]string{"A": "A", "B": "B"},
			ordered:   false,
			delimiter: ",",
		},
		"multiple selected, custom delimiter": {
			items: []item{
				{text: "A", selected: true, order: 1},
				{text: "B", selected: true, order: 2},
			},
			options:   map[string]string{"A": "A", "B": "B"},
			ordered:   false,
			delimiter: " | ",
		},
		"with label:value format": {
			items: []item{
				{text: "LabelA", selected: true, order: 1},
				{text: "LabelB", selected: true, order: 2},
			},
			options:   map[string]string{"LabelA": "ValueA", "LabelB": "ValueB"},
			ordered:   false,
			delimiter: "\n",
		},
		"ordered - should respect selection order": {
			items: []item{
				{text: "A", selected: true, order: 2},
				{text: "B", selected: true, order: 1},
				{text: "C", selected: true, order: 3},
			},
			options:   map[string]string{"A": "A", "B": "B", "C": "C"},
			ordered:   true,
			delimiter: ",",
		},
	} {
		t.Run(name, func(t *testing.T) {
			result := joinSelectedItems(tt.items, tt.options, tt.ordered, tt.delimiter)

			var expectedSelected []item
			for _, item := range tt.items {
				if item.selected {
					expectedSelected = append(expectedSelected, item)
				}
			}

			if tt.ordered && len(expectedSelected) > 1 {
				for i := range expectedSelected {
					for j := i + 1; j < len(expectedSelected); j++ {
						if expectedSelected[i].order > expectedSelected[j].order {
							expectedSelected[i], expectedSelected[j] = expectedSelected[j], expectedSelected[i]
						}
					}
				}
			}

			resultParts := strings.Split(result, tt.delimiter)

			if len(result) == 0 && len(expectedSelected) == 0 {
				return
			}

			if len(resultParts) != len(expectedSelected) {
				t.Errorf("expected %d items, got %d. result: %q",
					len(expectedSelected), len(resultParts), result)
			}

			for i, item := range expectedSelected {
				expectedValue := tt.options[item.text]
				if i < len(resultParts) && resultParts[i] != expectedValue {
					t.Errorf("expected item %d to be %q, got %q", i, expectedValue, resultParts[i])
				}
			}
		})
	}
}
