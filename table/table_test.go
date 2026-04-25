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

func createTestTable() table.Model {
	columns := []table.Column{
		{Title: "Name", Width: 10},
		{Title: "Age", Width: 4},
	}
	rows := []table.Row{
		{"Alice", "25"},
		{"Bob", "30"},
	}

	return table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
	)
}

func createTestModel() model {
	return model{
		table:     createTestTable(),
		selected:  nil,
		quitting:  false,
		showHelp:  true,
		hideCount: false,
		help:      help.New(),
		keymap:    defaultKeymap(),
		padding:   []int{0, 0, 0, 0},
		submitted: false,
	}
}

func TestUpdateSelectSetsSubmittedAndReturnsQuit(t *testing.T) {
	m := createTestModel()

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

func TestUpdateQuitDoesNotSetSubmittedAndReturnsQuit(t *testing.T) {
	m := createTestModel()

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

func TestUpdateAbortDoesNotSetSubmittedAndReturnsInterrupt(t *testing.T) {
	m := createTestModel()

	ctrlCKey := tea.KeyMsg{Type: tea.KeyCtrlC}
	updatedModel, cmd := m.Update(ctrlCKey)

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

	if cmd == nil {
		t.Error("expected interrupt command")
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

func TestQuitKeysIncludeExpectedKeys(t *testing.T) {
	km := defaultKeymap()

	quitKeys := km.Quit.Keys()
	expectedKeys := []string{"esc", "ctrl+q", "q"}

	for _, expected := range expectedKeys {
		found := false
		for _, actual := range quitKeys {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected Quit keymap to include %q", expected)
		}
	}
}

func TestAbortKeyIsCtrlC(t *testing.T) {
	km := defaultKeymap()

	abortKeys := km.Abort.Keys()
	found := false
	for _, key := range abortKeys {
		if key == "ctrl+c" {
			found = true
			break
		}
	}

	if !found {
		t.Error("expected Abort keymap to include ctrl+c")
	}
}

func TestSelectKeyIsEnter(t *testing.T) {
	km := defaultKeymap()

	selectKeys := km.Select.Keys()
	found := false
	for _, key := range selectKeys {
		if key == "enter" {
			found = true
			break
		}
	}

	if !found {
		t.Error("expected Select keymap to include enter")
	}
}
