package table

import (
	"testing"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/help"
)

func TestModelSubmittedField(t *testing.T) {
	m := model{
		table:     table.New(),
		selected:  nil,
		quitting:  false,
		showHelp:  true,
		hideCount: false,
		help:      help.New(),
		keymap:    defaultKeymap(),
		padding:   []int{0, 0, 0, 0},
		submitted: false,
	}

	if m.submitted != false {
		t.Errorf("expected submitted to be false initially, got %v", m.submitted)
	}
}

func TestUpdateSelectSetsSubmitted(t *testing.T) {
	columns := []table.Column{
		{Title: "Name", Width: 10},
		{Title: "Age", Width: 4},
	}
	rows := []table.Row{
		{"Alice", "25"},
		{"Bob", "30"},
	}

	tbl := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
	)

	m := model{
		table:     tbl,
		selected:  nil,
		quitting:  false,
		showHelp:  true,
		hideCount: false,
		help:      help.New(),
		keymap:    defaultKeymap(),
		padding:   []int{0, 0, 0, 0},
		submitted: false,
	}

	enterKey := tea.KeyMsg{Type: tea.KeyEnter}
	updatedModel, cmd := m.Update(enterKey)

	newModel, ok := updatedModel.(model)
	if !ok {
		t.Fatal("expected model type")
	}

	if !newModel.submitted {
		t.Error("expected submitted to be true after pressing enter")
	}

	if !newModel.quitting {
		t.Error("expected quitting to be true after pressing enter")
	}

	if cmd == nil {
		t.Error("expected quit command")
	}
}

func TestUpdateQuitDoesNotSetSubmitted(t *testing.T) {
	columns := []table.Column{
		{Title: "Name", Width: 10},
	}
	rows := []table.Row{
		{"Alice"},
	}

	tbl := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
	)

	m := model{
		table:     tbl,
		selected:  nil,
		quitting:  false,
		showHelp:  true,
		hideCount: false,
		help:      help.New(),
		keymap:    defaultKeymap(),
		padding:   []int{0, 0, 0, 0},
		submitted: false,
	}

	escKey := tea.KeyMsg{Type: tea.KeyEsc}
	updatedModel, cmd := m.Update(escKey)

	newModel, ok := updatedModel.(model)
	if !ok {
		t.Fatal("expected model type")
	}

	if newModel.submitted {
		t.Error("expected submitted to be false after pressing esc")
	}

	if !newModel.quitting {
		t.Error("expected quitting to be true after pressing esc")
	}

	if cmd == nil {
		t.Error("expected quit command")
	}
}

func TestUpdateAbortDoesNotSetSubmitted(t *testing.T) {
	columns := []table.Column{
		{Title: "Name", Width: 10},
	}
	rows := []table.Row{
		{"Alice"},
	}

	tbl := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
	)

	m := model{
		table:     tbl,
		selected:  nil,
		quitting:  false,
		showHelp:  true,
		hideCount: false,
		help:      help.New(),
		keymap:    defaultKeymap(),
		padding:   []int{0, 0, 0, 0},
		submitted: false,
	}

	ctrlCKey := tea.KeyMsg{Type: tea.KeyCtrlC}
	updatedModel, _ := m.Update(ctrlCKey)

	newModel, ok := updatedModel.(model)
	if !ok {
		t.Fatal("expected model type")
	}

	if newModel.submitted {
		t.Error("expected submitted to be false after pressing ctrl+c")
	}

	if !newModel.quitting {
		t.Error("expected quitting to be true after pressing ctrl+c")
	}
}

func TestDefaultKeymap(t *testing.T) {
	km := defaultKeymap()

	if km.Select.Keys() == nil {
		t.Error("expected Select keymap to have keys")
	}

	if km.Quit.Keys() == nil {
		t.Error("expected Quit keymap to have keys")
	}

	if km.Abort.Keys() == nil {
		t.Error("expected Abort keymap to have keys")
	}
}
