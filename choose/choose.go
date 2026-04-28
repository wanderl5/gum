// Package choose provides an interface to choose one option from a given list
// of options. The options can be provided as (new-line separated) stdin or a
// list of arguments.
//
// It is different from the filter command as it does not provide a fuzzy
// finding input, so it is best used for smaller lists of options.
//
// Let's pick from a list of gum flavors:
//
// $ gum choose "Strawberry" "Banana" "Cherry"
package choose

import (
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/paginator"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/exp/ordered"
	"github.com/rivo/uniseg"
)

func defaultKeymap() keymap {
	return keymap{
		Down: key.NewBinding(
			key.WithKeys("down", "j", "ctrl+j", "ctrl+n"),
		),
		Up: key.NewBinding(
			key.WithKeys("up", "k", "ctrl+k", "ctrl+p"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l", "ctrl+f"),
		),
		Left: key.NewBinding(
			key.WithKeys("left", "h", "ctrl+b"),
		),
		Home: key.NewBinding(
			key.WithKeys("g", "home"),
		),
		End: key.NewBinding(
			key.WithKeys("G", "end"),
		),
		ToggleAll: key.NewBinding(
			key.WithKeys("a", "A", "ctrl+a"),
			key.WithHelp("ctrl+a", "select all"),
			key.WithDisabled(),
		),
		Toggle: key.NewBinding(
			key.WithKeys(" ", "tab", "x", "ctrl+@"),
			key.WithHelp("x", "toggle"),
			key.WithDisabled(),
		),
		Abort: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "abort"),
		),
		Quit: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "quit"),
		),
		Submit: key.NewBinding(
			key.WithKeys("enter", "ctrl+q"),
			key.WithHelp("enter", "submit"),
		),
		FocusInSearch: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search"),
		),
		FocusOutSearch: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "blur search"),
		),
	}
}

type keymap struct {
	Down,
	Up,
	Right,
	Left,
	Home,
	End,
	ToggleAll,
	Toggle,
	Abort,
	Quit,
	Submit,
	FocusInSearch,
	FocusOutSearch key.Binding
}

// FullHelp implements help.KeyMap.
func (k keymap) FullHelp() [][]key.Binding { return nil }

// ShortHelp implements help.KeyMap.
func (k keymap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.Toggle,
		key.NewBinding(
			key.WithKeys("up", "down", "right", "left"),
			key.WithHelp("←↓↑→", "navigate"),
		),
		k.Submit,
		k.ToggleAll,
		k.FocusInSearch,
	}
}

type model struct {
	height           int
	padding          []int
	cursor           string
	selectedPrefix   string
	unselectedPrefix string
	cursorPrefix     string
	header           string
	items            []item
	filteredIndices  []int
	quitting         bool
	submitted        bool
	index            int
	limit            int
	numSelected      int
	currentOrder     int
	paginator        paginator.Model
	showHelp         bool
	help             help.Model
	keymap           keymap

	searchable       bool
	textinput        textinput.Model
	searchMatchStyle lipgloss.Style

	// styles
	cursorStyle       lipgloss.Style
	headerStyle       lipgloss.Style
	itemStyle         lipgloss.Style
	selectedItemStyle lipgloss.Style
}

type item struct {
	text     string
	selected bool
	order    int
}

func (m model) Init() tea.Cmd {
	if m.searchable {
		return textinput.Blink
	}
	return nil
}

func (m model) navigateDown(displayItems []item, start, end int) model {
	m.index++
	if m.index >= len(displayItems) {
		m.index = 0
		m.paginator.Page = 0
	}
	if m.index >= end {
		m.paginator.NextPage()
	}
	return m
}

func (m model) navigateUp(displayItems []item, start, end int) model {
	m.index--
	if m.index < 0 {
		m.index = len(displayItems) - 1
		m.paginator.Page = m.paginator.TotalPages - 1
	}
	if m.index < start {
		m.paginator.PrevPage()
	}
	return m
}

func (m model) navigateRight(displayItems []item) model {
	m.index = ordered.Clamp(m.index+m.height, 0, max(0, len(displayItems)-1))
	m.paginator.NextPage()
	return m
}

func (m model) navigateLeft(displayItems []item) model {
	m.index = ordered.Clamp(m.index-m.height, 0, max(0, len(displayItems)-1))
	m.paginator.PrevPage()
	return m
}

func (m model) navigateEnd(displayItems []item) model {
	m.index = max(0, len(displayItems)-1)
	m.paginator.Page = m.paginator.TotalPages - 1
	return m
}

func (m model) navigateHome() model {
	m.index = 0
	m.paginator.Page = 0
	return m
}

func (m model) doToggle(displayItems []item) model {
	if m.limit == 1 {
		return m
	}
	if len(displayItems) == 0 {
		return m
	}
	actualIdx := m.getActualIndex(m.index)
	if m.items[actualIdx].selected {
		m.items[actualIdx].selected = false
		m.numSelected--
	} else if m.numSelected < m.limit {
		m.items[actualIdx].selected = true
		m.items[actualIdx].order = m.currentOrder
		m.numSelected++
		m.currentOrder++
	}
	return m
}

func (m model) doToggleAll(displayItems []item) model {
	if m.limit <= 1 {
		return m
	}

	allDisplayedSelected := true
	for i := range displayItems {
		actualIdx := m.getActualIndex(i)
		if !m.items[actualIdx].selected {
			allDisplayedSelected = false
			break
		}
	}

	if allDisplayedSelected {
		return m.deselectAll()
	}
	return m.selectAll()
}

func (m model) handleSearchInputChanged(oldValue string, displayItems []item) (model, []item) {
	m.filterItems()
	newDisplayItems := m.getDisplayItems()
	if oldValue != m.textinput.Value() || len(newDisplayItems) != len(displayItems) {
		m.paginator.SetTotalPages((len(newDisplayItems) + m.height - 1) / m.height)
		m.paginator.Page = 0
		m.index = 0
	}
	return m, newDisplayItems
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var icmd tea.Cmd

	displayItems := m.getDisplayItems()

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m, nil

	case tea.KeyMsg:
		km := m.keymap
		start, end := m.paginator.GetSliceBounds(len(displayItems))

		if m.searchable && m.textinput.Focused() {
			shouldPassToTextinput := false
			oldSearchValue := m.textinput.Value()

			isKeyDown := msg.Type == tea.KeyDown
			isKeyUp := msg.Type == tea.KeyUp
			isKeyRight := msg.Type == tea.KeyRight
			isKeyLeft := msg.Type == tea.KeyLeft
			isKeyHome := msg.Type == tea.KeyHome
			isKeyEnd := msg.Type == tea.KeyEnd
			isKeySpace := msg.Type == tea.KeySpace
			isKeyTab := msg.Type == tea.KeyTab
			isKeyEnter := msg.Type == tea.KeyEnter
			isKeyEsc := msg.Type == tea.KeyEsc
			isCtrlA := msg.Type == tea.KeyCtrlA
			isKeyX := msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && (msg.Runes[0] == 'x' || msg.Runes[0] == 'X')
			isKeyCtrlC := msg.Type == tea.KeyCtrlC

			switch {
			case isKeyEsc:
				m.textinput.Blur()
			case isKeyCtrlC:
				m.quitting = true
				return m, tea.Interrupt
			case isKeyEnter:
				m.quitting = true
				if m.limit <= 1 && m.numSelected < 1 && len(displayItems) > 0 {
					actualIdx := m.getActualIndex(m.index)
					m.items[actualIdx].selected = true
				}
				m.submitted = true
				return m, tea.Quit
			case isKeyDown:
				m = m.navigateDown(displayItems, start, end)
			case isKeyUp:
				m = m.navigateUp(displayItems, start, end)
			case isKeyRight:
				m = m.navigateRight(displayItems)
			case isKeyLeft:
				m = m.navigateLeft(displayItems)
			case isKeyEnd:
				m = m.navigateEnd(displayItems)
			case isKeyHome:
				m = m.navigateHome()
			case isKeySpace || isKeyTab || isKeyX:
				m = m.doToggle(displayItems)
			case isCtrlA:
				m = m.doToggleAll(displayItems)
			default:
				shouldPassToTextinput = true
			}

			if shouldPassToTextinput {
				m.textinput, icmd = m.textinput.Update(msg)
				if m.textinput.Value() != oldSearchValue {
					m, displayItems = m.handleSearchInputChanged(oldSearchValue, displayItems)
				}
			}
		} else {
			switch {
			case key.Matches(msg, km.FocusInSearch):
				if m.searchable {
					m.textinput.Focus()
				}
			case key.Matches(msg, km.Down):
				m = m.navigateDown(displayItems, start, end)
			case key.Matches(msg, km.Up):
				m = m.navigateUp(displayItems, start, end)
			case key.Matches(msg, km.Right):
				m = m.navigateRight(displayItems)
			case key.Matches(msg, km.Left):
				m = m.navigateLeft(displayItems)
			case key.Matches(msg, km.End):
				m = m.navigateEnd(displayItems)
			case key.Matches(msg, km.Home):
				m = m.navigateHome()
			case key.Matches(msg, km.ToggleAll):
				m = m.doToggleAll(displayItems)
			case key.Matches(msg, km.Quit):
				m.quitting = true
				return m, tea.Quit
			case key.Matches(msg, km.Abort):
				m.quitting = true
				return m, tea.Interrupt
			case key.Matches(msg, km.Toggle):
				m = m.doToggle(displayItems)
			case key.Matches(msg, km.Submit):
				m.quitting = true
				if m.limit <= 1 && m.numSelected < 1 && len(displayItems) > 0 {
					actualIdx := m.getActualIndex(m.index)
					m.items[actualIdx].selected = true
				}
				m.submitted = true
				return m, tea.Quit
			}
		}
	}

	if m.searchable {
		m.keymap.FocusInSearch.SetEnabled(!m.textinput.Focused())
		m.keymap.FocusOutSearch.SetEnabled(m.textinput.Focused())
	}

	var pcmd tea.Cmd
	m.paginator, pcmd = m.paginator.Update(msg)

	return m, tea.Batch(icmd, pcmd)
}

func (m model) selectAll() model {
	displayItems := m.getDisplayItems()
	for displayIdx := range displayItems {
		if m.numSelected >= m.limit {
			break
		}
		actualIdx := m.getActualIndex(displayIdx)
		if m.items[actualIdx].selected {
			continue
		}
		m.items[actualIdx].selected = true
		m.items[actualIdx].order = m.currentOrder
		m.numSelected++
		m.currentOrder++
	}
	return m
}

func (m model) deselectAll() model {
	displayItems := m.getDisplayItems()
	for displayIdx := range displayItems {
		actualIdx := m.getActualIndex(displayIdx)
		if m.items[actualIdx].selected {
			m.items[actualIdx].selected = false
			m.items[actualIdx].order = 0
			m.numSelected--
		}
	}
	return m
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	var s strings.Builder

	displayItems := m.getDisplayItems()
	start, end := m.paginator.GetSliceBounds(len(displayItems))

	for i := start; i < end; i++ {
		item := displayItems[i]
		displayIndex := i - start

		if displayIndex == m.index%m.height {
			s.WriteString(m.cursorStyle.Render(m.cursor))
		} else {
			s.WriteString(strings.Repeat(" ", lipgloss.Width(m.cursor)))
		}

		highlightedText := m.highlightText(item.text)

		if item.selected {
			s.WriteString(m.selectedItemStyle.Render(m.selectedPrefix + highlightedText))
		} else if displayIndex == m.index%m.height {
			s.WriteString(m.cursorStyle.Render(m.cursorPrefix + highlightedText))
		} else {
			s.WriteString(m.itemStyle.Render(m.unselectedPrefix + highlightedText))
		}
		if displayIndex != m.height-1 || i != end-1 {
			s.WriteRune('\n')
		}
	}

	if m.paginator.TotalPages > 1 {
		s.WriteString(strings.Repeat("\n", m.height-m.paginator.ItemsOnPage(len(displayItems))+1))
		s.WriteString("  " + m.paginator.View())
	}

	var parts []string

	if m.header != "" {
		parts = append(parts, m.headerStyle.Render(m.header))
	}
	if m.searchable {
		parts = append(parts, m.textinput.View())
	}
	parts = append(parts, s.String())
	if m.showHelp {
		parts = append(parts, "", m.help.View(m.keymap))
	}

	view := lipgloss.JoinVertical(lipgloss.Left, parts...)
	return lipgloss.NewStyle().
		Padding(m.padding...).
		Render(view)
}

func (m model) getDisplayItems() []item {
	if !m.searchable || m.filteredIndices == nil {
		return m.items
	}
	displayItems := make([]item, len(m.filteredIndices))
	for i, idx := range m.filteredIndices {
		displayItems[i] = m.items[idx]
	}
	return displayItems
}

func (m model) getActualIndex(displayIndex int) int {
	if !m.searchable || m.filteredIndices == nil {
		return displayIndex
	}
	if displayIndex >= 0 && displayIndex < len(m.filteredIndices) {
		return m.filteredIndices[displayIndex]
	}
	return displayIndex
}

func (m *model) filterItems() {
	if !m.searchable {
		return
	}
	searchText := strings.ToLower(m.textinput.Value())
	if searchText == "" {
		m.filteredIndices = nil
		return
	}
	m.filteredIndices = []int{}
	for i, item := range m.items {
		if strings.Contains(strings.ToLower(item.text), searchText) {
			m.filteredIndices = append(m.filteredIndices, i)
		}
	}
}

func (m model) highlightText(text string) string {
	if !m.searchable || m.textinput.Value() == "" {
		return text
	}
	searchText := strings.ToLower(m.textinput.Value())
	lowerText := strings.ToLower(text)
	matchedIndexes := []int{}
	pos := 0
	for {
		idx := strings.Index(lowerText[pos:], searchText)
		if idx == -1 {
			break
		}
		for i := 0; i < len(searchText); i++ {
			matchedIndexes = append(matchedIndexes, pos+idx+i)
		}
		pos = pos + idx + len(searchText)
	}
	if len(matchedIndexes) == 0 {
		return text
	}
	ranges := matchedRanges(matchedIndexes)
	var lipglossRanges []lipgloss.Range
	for _, rng := range ranges {
		start, stop := bytePosToVisibleCharPos(text, rng)
		lipglossRanges = append(lipglossRanges, lipgloss.NewRange(start, stop+1, m.searchMatchStyle))
	}
	return lipgloss.StyleRanges(text, lipglossRanges...)
}

func matchedRanges(in []int) [][2]int {
	if len(in) == 0 {
		return [][2]int{}
	}
	current := [2]int{in[0], in[0]}
	if len(in) == 1 {
		return [][2]int{current}
	}
	var out [][2]int
	for i := 1; i < len(in); i++ {
		if in[i] == current[1]+1 {
			current[1] = in[i]
		} else {
			out = append(out, current)
			current = [2]int{in[i], in[i]}
		}
	}
	out = append(out, current)
	return out
}

func bytePosToVisibleCharPos(str string, rng [2]int) (int, int) {
	bytePos, byteStart, byteStop := 0, rng[0], rng[1]
	pos, start, stop := 0, 0, 0
	gr := uniseg.NewGraphemes(str)
	for byteStart > bytePos {
		if !gr.Next() {
			break
		}
		bytePos += len(gr.Str())
		pos += max(1, gr.Width())
	}
	start = pos
	for byteStop > bytePos {
		if !gr.Next() {
			break
		}
		bytePos += len(gr.Str())
		pos += max(1, gr.Width())
	}
	stop = pos
	return start, stop
}
