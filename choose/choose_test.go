package choose

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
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

func TestBytePosToVisibleCharPos(t *testing.T) {
	str := "abcdef"
	rng := [2]int{2, 4}
	start, stop := bytePosToVisibleCharPos(str, rng)
	if start != 2 || stop != 4 {
		t.Errorf("expected start=2, stop=4, got start=%d, stop=%d", start, stop)
	}
}

func TestGetDisplayItems(t *testing.T) {
	m := model{
		searchable: false,
		items: []item{
			{text: "Apple"},
			{text: "Banana"},
			{text: "Cherry"},
		},
	}

	items := m.getDisplayItems()
	if len(items) != 3 {
		t.Errorf("expected 3 items, got %d", len(items))
	}
	if items[0].text != "Apple" || items[1].text != "Banana" || items[2].text != "Cherry" {
		t.Errorf("unexpected items: %v", items)
	}

	m.searchable = true
	m.filteredIndices = []int{0, 2}
	items = m.getDisplayItems()
	if len(items) != 2 {
		t.Errorf("expected 2 filtered items, got %d", len(items))
	}
	if items[0].text != "Apple" || items[1].text != "Cherry" {
		t.Errorf("unexpected filtered items: %v", items)
	}
}

func TestGetActualIndex(t *testing.T) {
	m := model{
		searchable: false,
		items: []item{
			{text: "Apple"},
			{text: "Banana"},
			{text: "Cherry"},
		},
	}

	if idx := m.getActualIndex(1); idx != 1 {
		t.Errorf("expected 1, got %d", idx)
	}

	m.searchable = true
	m.filteredIndices = []int{2, 0}

	if idx := m.getActualIndex(0); idx != 2 {
		t.Errorf("expected 2, got %d", idx)
	}
	if idx := m.getActualIndex(1); idx != 0 {
		t.Errorf("expected 0, got %d", idx)
	}
	if idx := m.getActualIndex(5); idx != 5 {
		t.Errorf("expected 5 (out of bounds), got %d", idx)
	}
}

func TestFilterItems(t *testing.T) {
	ti := textinput.New()
	ti.SetValue("")

	m := model{
		searchable: true,
		textinput:  ti,
		items: []item{
			{text: "Apple"},
			{text: "Banana"},
			{text: "Cherry"},
			{text: "Pineapple"},
		},
	}

	m.filterItems()
	if m.filteredIndices != nil {
		t.Errorf("expected nil when search is empty, got %v", m.filteredIndices)
	}

	ti2 := textinput.New()
	ti2.SetValue("apple")
	m.textinput = ti2
	m.filterItems()

	if m.filteredIndices == nil {
		t.Error("expected filtered indices, got nil")
	}
	if len(m.filteredIndices) != 2 {
		t.Errorf("expected 2 matches, got %d", len(m.filteredIndices))
	}
	if m.filteredIndices[0] != 0 || m.filteredIndices[1] != 3 {
		t.Errorf("expected indices [0, 3], got %v", m.filteredIndices)
	}

	ti3 := textinput.New()
	ti3.SetValue("xyz")
	m.textinput = ti3
	m.filterItems()
	if len(m.filteredIndices) != 0 {
		t.Errorf("expected 0 matches, got %d", len(m.filteredIndices))
	}
}

func TestFilterItemsCaseInsensitive(t *testing.T) {
	ti := textinput.New()
	ti.SetValue("BAN")

	m := model{
		searchable: true,
		textinput:  ti,
		items: []item{
			{text: "Apple"},
			{text: "Banana"},
			{text: "cherry"},
		},
	}

	m.filterItems()
	if len(m.filteredIndices) != 1 {
		t.Errorf("expected 1 match, got %d", len(m.filteredIndices))
	}
	if m.filteredIndices[0] != 1 {
		t.Errorf("expected index 1, got %d", m.filteredIndices[0])
	}
}

func TestFilterItemsPreservesOrder(t *testing.T) {
	ti := textinput.New()
	ti.SetValue("a")

	m := model{
		searchable: true,
		textinput:  ti,
		items: []item{
			{text: "Banana"},
			{text: "Apple"},
			{text: "Cherry"},
			{text: "Pineapple"},
		},
	}

	m.filterItems()
	if len(m.filteredIndices) != 3 {
		t.Errorf("expected 3 matches, got %d", len(m.filteredIndices))
	}
	if m.filteredIndices[0] != 0 || m.filteredIndices[1] != 1 || m.filteredIndices[2] != 3 {
		t.Errorf("expected indices [0, 1, 3] (preserving original order), got %v", m.filteredIndices)
	}
}

func TestSelectAllWithFilter(t *testing.T) {
	m := model{
		searchable:      true,
		filteredIndices: []int{1, 3},
		items: []item{
			{text: "Apple", selected: false},
			{text: "Banana", selected: false},
			{text: "Cherry", selected: false},
			{text: "Date", selected: false},
		},
		limit:        10,
		numSelected:  0,
		currentOrder: 0,
	}

	m = m.selectAll()

	if m.items[0].selected {
		t.Error("Apple should not be selected (not in filter)")
	}
	if !m.items[1].selected {
		t.Error("Banana should be selected (in filter)")
	}
	if m.items[2].selected {
		t.Error("Cherry should not be selected (not in filter)")
	}
	if !m.items[3].selected {
		t.Error("Date should be selected (in filter)")
	}
	if m.numSelected != 2 {
		t.Errorf("expected 2 selected, got %d", m.numSelected)
	}
}

func TestDeselectAllWithFilter(t *testing.T) {
	m := model{
		searchable:      true,
		filteredIndices: []int{1, 3},
		items: []item{
			{text: "Apple", selected: true, order: 1},
			{text: "Banana", selected: true, order: 2},
			{text: "Cherry", selected: true, order: 3},
			{text: "Date", selected: true, order: 4},
		},
		limit:       10,
		numSelected: 4,
	}

	m = m.deselectAll()

	if !m.items[0].selected {
		t.Error("Apple should remain selected (not in filter)")
	}
	if m.items[1].selected {
		t.Error("Banana should be deselected (in filter)")
	}
	if !m.items[2].selected {
		t.Error("Cherry should remain selected (not in filter)")
	}
	if m.items[3].selected {
		t.Error("Date should be deselected (in filter)")
	}
}

func TestSelectAllWithoutFilter(t *testing.T) {
	m := model{
		searchable:      false,
		filteredIndices: nil,
		items: []item{
			{text: "Apple", selected: false},
			{text: "Banana", selected: false},
			{text: "Cherry", selected: false},
		},
		limit:        10,
		numSelected:  0,
		currentOrder: 0,
	}

	m = m.selectAll()

	if !m.items[0].selected || !m.items[1].selected || !m.items[2].selected {
		t.Error("all items should be selected")
	}
	if m.numSelected != 3 {
		t.Errorf("expected 3 selected, got %d", m.numSelected)
	}
}
