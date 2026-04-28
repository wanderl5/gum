package choose

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/bubbles/paginator"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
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
	if m.numSelected != 2 {
		t.Errorf("expected numSelected=2 (Apple and Cherry remaining), got %d", m.numSelected)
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

func setupTestModel(searchable bool, items []string, height int) model {
	itemList := make([]item, len(items))
	for i, text := range items {
		itemList[i] = item{text: text, selected: false, order: 0}
	}

	km := defaultKeymap()
	km.Toggle.SetEnabled(true)
	km.ToggleAll.SetEnabled(true)

	ti := textinput.New()
	if searchable {
		ti.Focus()
		km.FocusInSearch.SetEnabled(false)
	}

	pager := paginator.New()
	pager.SetTotalPages((len(itemList) + height - 1) / height)
	pager.PerPage = height
	pager.Type = paginator.Dots
	pager.KeyMap = paginator.KeyMap{}

	return model{
		searchable:      searchable,
		textinput:       ti,
		items:           itemList,
		filteredIndices: nil,
		index:           0,
		limit:           10,
		numSelected:     0,
		currentOrder:    0,
		height:          height,
		paginator:       pager,
		keymap:          km,
	}
}

func applySearchFilter(m model, searchText string) model {
	m.textinput.SetValue(searchText)
	m.filterItems()

	displayItems := m.getDisplayItems()
	m.paginator.SetTotalPages((len(displayItems) + m.height - 1) / m.height)
	m.paginator.Page = 0
	m.index = 0

	return m
}

func TestSearchableNavigationWhileInputFocused(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry", "Date", "Grape", "Fig"}
	m := setupTestModel(true, items, 10)

	if m.index != 0 {
		t.Errorf("expected index=0, got %d", m.index)
	}

	m = applySearchFilter(m, "a")
	if len(m.filteredIndices) != 3 {
		t.Errorf("expected 3 matches for 'a' (Apple, Date, Grape), got %d", len(m.filteredIndices))
	}

	displayItems := m.getDisplayItems()
	if displayItems[0].text != "Apple" || displayItems[1].text != "Date" || displayItems[2].text != "Grape" {
		t.Errorf("expected [Apple, Date, Grape], got %v", displayItems)
	}

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	modelAny, _ := m.Update(msgDown)
	m = modelAny.(model)
	if m.index != 1 {
		t.Errorf("expected index=1 after Down, got %d", m.index)
	}
	if !m.textinput.Focused() {
		t.Error("textinput should still be focused after Down")
	}

	modelAny, _ = m.Update(msgDown)
	m = modelAny.(model)
	if m.index != 2 {
		t.Errorf("expected index=2 after Down, got %d", m.index)
	}

	msgUp := tea.KeyMsg{Type: tea.KeyUp}
	modelAny, _ = m.Update(msgUp)
	m = modelAny.(model)
	if m.index != 1 {
		t.Errorf("expected index=1 after Up, got %d", m.index)
	}
}

func TestSearchableToggleWhileInputFocused(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry", "Date"}
	m := setupTestModel(true, items, 10)

	m = applySearchFilter(m, "a")
	if len(m.filteredIndices) != 2 {
		t.Errorf("expected 2 matches for 'a' (Apple, Date), got %d", len(m.filteredIndices))
	}

	displayItems := m.getDisplayItems()
	if displayItems[0].text != "Apple" || displayItems[1].text != "Date" {
		t.Errorf("expected [Apple, Date], got %v", displayItems)
	}

	msgSpace := tea.KeyMsg{Type: tea.KeySpace}
	modelAny, _ := m.Update(msgSpace)
	m = modelAny.(model)

	actualIdx := m.getActualIndex(m.index)
	if !m.items[actualIdx].selected {
		t.Error("Apple should be selected after toggle")
	}
	if m.numSelected != 1 {
		t.Errorf("expected numSelected=1, got %d", m.numSelected)
	}

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	modelAny, _ = m.Update(msgDown)
	m = modelAny.(model)
	if m.index != 1 {
		t.Errorf("expected index=1, got %d", m.index)
	}

	modelAny, _ = m.Update(msgSpace)
	m = modelAny.(model)
	actualIdx2 := m.getActualIndex(m.index)
	if !m.items[actualIdx2].selected {
		t.Error("Date should be selected after toggle")
	}
	if m.numSelected != 2 {
		t.Errorf("expected numSelected=2, got %d", m.numSelected)
	}
}

func TestSearchableEscBlursInput(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry"}
	m := setupTestModel(true, items, 10)

	if !m.textinput.Focused() {
		t.Error("textinput should be focused initially")
	}

	m = applySearchFilter(m, "app")
	if len(m.filteredIndices) != 1 {
		t.Errorf("expected 1 match for 'app', got %d", len(m.filteredIndices))
	}

	msgEsc := tea.KeyMsg{Type: tea.KeyEsc}
	modelAny, _ := m.Update(msgEsc)
	m = modelAny.(model)

	if m.textinput.Focused() {
		t.Error("textinput should be blurred after Esc")
	}
	if m.textinput.Value() != "app" {
		t.Errorf("search text should be preserved after Esc, got '%s'", m.textinput.Value())
	}
	if m.filteredIndices == nil || len(m.filteredIndices) != 1 {
		t.Error("filter results should be preserved after Esc")
	}
}

func TestSearchableEscWithEmptyInput(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry"}
	m := setupTestModel(true, items, 10)

	m = applySearchFilter(m, "")

	msgEsc := tea.KeyMsg{Type: tea.KeyEsc}
	modelAny, _ := m.Update(msgEsc)
	m = modelAny.(model)

	if m.textinput.Focused() {
		t.Error("textinput should be blurred after Esc with empty input")
	}
}

func TestSearchableToggleAllWhileInputFocused(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry", "Date", "Elderberry"}
	m := setupTestModel(true, items, 10)

	m = applySearchFilter(m, "a")

	displayItems := m.getDisplayItems()
	if len(displayItems) != 2 {
		t.Errorf("expected 2 matches for 'a' (Apple, Date), got %d", len(displayItems))
	}

	msgCtrlA := tea.KeyMsg{Type: tea.KeyCtrlA}
	modelAny, _ := m.Update(msgCtrlA)
	m = modelAny.(model)

	if m.numSelected != 2 {
		t.Errorf("expected 2 selected after ToggleAll, got %d", m.numSelected)
	}
	if !m.items[0].selected || !m.items[3].selected {
		t.Error("all filtered items should be selected")
	}
	if m.items[1].selected || m.items[2].selected || m.items[4].selected {
		t.Error("non-filtered items should NOT be selected")
	}

	modelAny, _ = m.Update(msgCtrlA)
	m = modelAny.(model)
	if m.numSelected != 0 {
		t.Errorf("expected 0 selected after second ToggleAll, got %d", m.numSelected)
	}
}

func TestMaintainsSelectionOutsideFilter(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry", "Date"}
	m := setupTestModel(true, items, 10)

	m = applySearchFilter(m, "")

	msgSpace := tea.KeyMsg{Type: tea.KeySpace}
	modelAny, _ := m.Update(msgSpace)
	m = modelAny.(model)
	if m.numSelected != 1 {
		t.Errorf("expected 1 selected, got %d", m.numSelected)
	}

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	modelAny, _ = m.Update(msgDown)
	m = modelAny.(model)
	modelAny, _ = m.Update(msgSpace)
	m = modelAny.(model)
	if m.numSelected != 2 {
		t.Errorf("expected 2 selected, got %d", m.numSelected)
	}

	if !m.textinput.Focused() {
		m.textinput.Focus()
	}
	m = applySearchFilter(m, "c")

	displayItems := m.getDisplayItems()
	if len(displayItems) != 1 || displayItems[0].text != "Cherry" {
		t.Errorf("expected [Cherry], got %v", displayItems)
	}

	actualIdx := m.getActualIndex(m.index)
	if m.items[actualIdx].selected {
		t.Error("Cherry should not be selected initially")
	}
	if m.numSelected != 2 {
		t.Errorf("numSelected should remain 2 (Apple and Blueberry), got %d", m.numSelected)
	}

	msgCtrlA := tea.KeyMsg{Type: tea.KeyCtrlA}
	modelAny, _ = m.Update(msgCtrlA)
	m = modelAny.(model)

	if m.numSelected != 3 {
		t.Errorf("expected numSelected=3 (Apple, Blueberry, Cherry), got %d", m.numSelected)
	}
	if !m.items[2].selected {
		t.Error("Cherry should be selected")
	}

	modelAny, _ = m.Update(msgCtrlA)
	m = modelAny.(model)
	if m.numSelected != 2 {
		t.Errorf("expected numSelected=2 (Apple and Blueberry only), got %d", m.numSelected)
	}
	if m.items[2].selected {
		t.Error("Cherry should be deselected")
	}
	if !m.items[0].selected || !m.items[1].selected {
		t.Error("Apple and Blueberry should remain selected")
	}
}

func typeChar(m model, char rune) model {
	msg := tea.KeyMsg{
		Type:  tea.KeyRunes,
		Runes: []rune{char},
		Alt:   false,
	}
	modelAny, _ := m.Update(msg)
	return modelAny.(model)
}

func TestSearchableInputCharNotTriggerToggleAll(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry", "Date"}
	m := setupTestModel(true, items, 10)

	if m.numSelected != 0 {
		t.Errorf("expected 0 selected initially, got %d", m.numSelected)
	}

	m = typeChar(m, 'a')

	if m.textinput.Value() != "a" {
		t.Errorf("expected textinput value 'a', got '%s'", m.textinput.Value())
	}
	if m.numSelected != 0 {
		t.Errorf("typing 'a' should not trigger ToggleAll, got %d selected", m.numSelected)
	}

	filtered := m.getDisplayItems()
	if len(filtered) != 2 || filtered[0].text != "Apple" || filtered[1].text != "Date" {
		t.Errorf("expected filtered [Apple, Date], got %v", filtered)
	}

	m = typeChar(m, 'A')
	if m.textinput.Value() != "aA" {
		t.Errorf("expected textinput value 'aA', got '%s'", m.textinput.Value())
	}
	if m.numSelected != 0 {
		t.Errorf("typing 'A' should not trigger ToggleAll, got %d selected", m.numSelected)
	}
}

func TestSearchableSpaceTriggersToggleNotInput(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry", "Date"}
	m := setupTestModel(true, items, 10)

	m = applySearchFilter(m, "a")

	displayItems := m.getDisplayItems()
	if len(displayItems) != 2 {
		t.Errorf("expected 2 matches, got %d", len(displayItems))
	}

	oldValue := m.textinput.Value()

	msgSpace := tea.KeyMsg{Type: tea.KeySpace}
	modelAny, _ := m.Update(msgSpace)
	m = modelAny.(model)

	if m.textinput.Value() != oldValue {
		t.Errorf("space should not change textinput value, got '%s' (expected '%s')", m.textinput.Value(), oldValue)
	}

	actualIdx := m.getActualIndex(m.index)
	if !m.items[actualIdx].selected {
		t.Error("space should trigger toggle, Apple should be selected")
	}
	if m.numSelected != 1 {
		t.Errorf("expected 1 selected, got %d", m.numSelected)
	}
}

func TestSearchableXTriggersToggleNotInput(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry", "Date"}
	m := setupTestModel(true, items, 10)

	m = applySearchFilter(m, "a")

	oldValue := m.textinput.Value()

	msgX := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}}
	modelAny, _ := m.Update(msgX)
	m = modelAny.(model)

	if m.textinput.Value() != oldValue {
		t.Errorf("x should not change textinput value, got '%s' (expected '%s')", m.textinput.Value(), oldValue)
	}

	actualIdx := m.getActualIndex(m.index)
	if !m.items[actualIdx].selected {
		t.Error("x should trigger toggle, Apple should be selected")
	}
	if m.numSelected != 1 {
		t.Errorf("expected 1 selected, got %d", m.numSelected)
	}
}

func TestSearchableFullWorkflow(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry", "Date", "Grape"}
	m := setupTestModel(true, items, 10)

	if !m.textinput.Focused() {
		t.Error("textinput should be focused initially")
	}

	m = typeChar(m, 'a')
	if m.textinput.Value() != "a" {
		t.Errorf("expected 'a' in input, got '%s'", m.textinput.Value())
	}

	filtered := m.getDisplayItems()
	if len(filtered) != 3 || filtered[0].text != "Apple" || filtered[1].text != "Date" || filtered[2].text != "Grape" {
		t.Errorf("expected [Apple, Date, Grape], got %v", filtered)
	}
	if m.numSelected != 0 {
		t.Errorf("typing 'a' should not select anything, got %d", m.numSelected)
	}

	msgDown := tea.KeyMsg{Type: tea.KeyDown}
	modelAny, _ := m.Update(msgDown)
	m = modelAny.(model)
	if m.index != 1 {
		t.Errorf("expected index=1 after Down, got %d", m.index)
	}
	if !m.textinput.Focused() {
		t.Error("textinput should still be focused after Down")
	}

	msgSpace := tea.KeyMsg{Type: tea.KeySpace}
	modelAny, _ = m.Update(msgSpace)
	m = modelAny.(model)

	actualIdx := m.getActualIndex(m.index)
	if !m.items[actualIdx].selected {
		t.Error("Date should be selected after space")
	}
	if m.numSelected != 1 {
		t.Errorf("expected 1 selected, got %d", m.numSelected)
	}

	msgCtrlA := tea.KeyMsg{Type: tea.KeyCtrlA}
	modelAny, _ = m.Update(msgCtrlA)
	m = modelAny.(model)

	if m.numSelected != 3 {
		t.Errorf("expected 3 selected after Ctrl+A, got %d", m.numSelected)
	}
	if !m.items[0].selected || !m.items[3].selected || !m.items[4].selected {
		t.Error("Apple, Date, Grape should all be selected")
	}

	msgEnter := tea.KeyMsg{Type: tea.KeyEnter}
	modelAny, _ = m.Update(msgEnter)
	m = modelAny.(model)

	if !m.quitting {
		t.Error("model should be quitting after Enter")
	}
	if !m.submitted {
		t.Error("model should be submitted after Enter")
	}
}

func TestSearchableSubmitSingleSelect(t *testing.T) {
	items := []string{"Apple", "Blueberry", "Cherry"}
	m := setupTestModel(true, items, 5)
	m.limit = 1

	m = typeChar(m, 'b')
	m = typeChar(m, 'l')
	m = typeChar(m, 'u')

	if m.textinput.Value() != "blu" {
		t.Errorf("expected 'blu' in input, got '%s'", m.textinput.Value())
	}

	filtered := m.getDisplayItems()
	if len(filtered) != 1 || filtered[0].text != "Blueberry" {
		t.Errorf("expected [Blueberry], got %v", filtered)
	}
	if m.index != 0 {
		t.Errorf("expected index=0, got %d", m.index)
	}
	if m.numSelected != 0 {
		t.Errorf("expected 0 selected, got %d", m.numSelected)
	}

	msgEnter := tea.KeyMsg{Type: tea.KeyEnter}
	modelAny, _ := m.Update(msgEnter)
	m = modelAny.(model)

	if !m.submitted {
		t.Error("should be submitted")
	}
	actualIdx := m.getActualIndex(0)
	if !m.items[actualIdx].selected {
		t.Error("Blueberry should be selected on submit")
	}
}
