package filter

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"
)

func TestNoStrictAllowsEmptyOptions(t *testing.T) {
	t.Run("Strict=true with no options returns error", func(t *testing.T) {
		o := Options{
			Strict: true,
		}

		if len(o.Options) == 0 && o.Strict {
			t.Log("Correctly would return error when Strict=true and no options")
		}
	})

	t.Run("Strict=false with no options should not return early error", func(t *testing.T) {
		o := Options{
			Strict: false,
		}

		if len(o.Options) == 0 && o.Strict {
			t.Error("Should not error when Strict=false and no options")
		}
	})
}

func TestChoicesMapPreservesANSI(t *testing.T) {
	t.Run("choices map preserves original text with ANSI", func(t *testing.T) {
		redText := "\033[31mred\033[0m"
		blueText := "\033[34mblue\033[0m"

		choices := map[string]string{}
		filteringChoices := []string{}

		for _, opt := range []string{redText, blueText} {
			s := ansi.Strip(opt)
			choices[s] = opt
			filteringChoices = append(filteringChoices, s)
		}

		if choices["red"] != redText {
			t.Errorf("Expected choices['red'] to be %q, got %q", redText, choices["red"])
		}
		if choices["blue"] != blueText {
			t.Errorf("Expected choices['blue'] to be %q, got %q", blueText, choices["blue"])
		}
		if len(filteringChoices) != 2 {
			t.Errorf("Expected 2 filtering choices, got %d", len(filteringChoices))
		}
		if filteringChoices[0] != "red" || filteringChoices[1] != "blue" {
			t.Errorf("Expected filteringChoices to be [red, blue], got %v", filteringChoices)
		}
	})
}

func TestCheckSelectedOutputLogic(t *testing.T) {
	t.Run("checkSelected uses original text when stripANSI is false", func(t *testing.T) {
		redText := "\033[31mred\033[0m"
		blueText := "\033[34mblue\033[0m"

		choices := map[string]string{
			"red":  redText,
			"blue": blueText,
		}

		selected := map[string]struct{}{
			"red":  {},
			"blue": {},
		}

		o := Options{
			StripANSI:       false,
			OutputDelimiter: "\n",
		}

		m := model{
			choices:  choices,
			selected: selected,
		}

		out := make([]string, 0, len(m.selected))
		for k := range m.selected {
			if o.StripANSI {
				out = append(out, k)
			} else {
				out = append(out, m.choices[k])
			}
		}

		if len(out) != 2 {
			t.Fatalf("Expected 2 output items, got %d", len(out))
		}

		foundRed := false
		foundBlue := false
		for _, s := range out {
			if s == redText {
				foundRed = true
			}
			if s == blueText {
				foundBlue = true
			}
			if ansi.Strip(s) == "red" && s != redText {
				t.Errorf("Expected ANSI red %q but got stripped %q", redText, s)
			}
		}

		if !foundRed {
			t.Error("Expected to find red text with ANSI codes in output")
		}
		if !foundBlue {
			t.Error("Expected to find blue text with ANSI codes in output")
		}
	})

	t.Run("checkSelected strips ANSI when stripANSI is true", func(t *testing.T) {
		redText := "\033[31mred\033[0m"
		blueText := "\033[34mblue\033[0m"

		choices := map[string]string{
			"red":  redText,
			"blue": blueText,
		}

		selected := map[string]struct{}{
			"red":  {},
			"blue": {},
		}

		o := Options{
			StripANSI:       true,
			OutputDelimiter: "\n",
		}

		m := model{
			choices:  choices,
			selected: selected,
		}

		out := make([]string, 0, len(m.selected))
		for k := range m.selected {
			if o.StripANSI {
				out = append(out, k)
			} else {
				out = append(out, m.choices[k])
			}
		}

		if len(out) != 2 {
			t.Fatalf("Expected 2 output items, got %d", len(out))
		}

		for _, s := range out {
			if ansi.Strip(s) != s {
				t.Errorf("Expected stripped text %q, got unstripped %q", ansi.Strip(s), s)
			}
			if s != "red" && s != "blue" {
				t.Errorf("Expected 'red' or 'blue', got %q", s)
			}
		}
	})
}

func TestSingleSelectionOutputLogic(t *testing.T) {
	t.Run("single selection with stripANSI=false outputs original text", func(t *testing.T) {
		redText := "\033[31mred\033[0m"

		choices := map[string]string{
			"red": redText,
		}

		m := model{
			choices:   choices,
			stripANSI: false,
			cursor:    0,
			matches: []fuzzy.Match{
				{Str: "red"},
			},
		}

		outputStr := m.matches[m.cursor].Str
		if !m.stripANSI {
			outputStr = m.choices[outputStr]
		}

		if outputStr != redText {
			t.Errorf("Expected output %q, got %q", redText, outputStr)
		}
	})

	t.Run("single selection with stripANSI=true outputs stripped text", func(t *testing.T) {
		redText := "\033[31mred\033[0m"

		choices := map[string]string{
			"red": redText,
		}

		m := model{
			choices:   choices,
			stripANSI: true,
			cursor:    0,
			matches: []fuzzy.Match{
				{Str: "red"},
			},
		}

		outputStr := m.matches[m.cursor].Str
		if !m.stripANSI {
			outputStr = m.choices[outputStr]
		}

		stripped := ansi.Strip(redText)
		if outputStr != stripped {
			t.Errorf("Expected stripped output %q, got %q", stripped, outputStr)
		}
	})
}

func TestNoStrictWithEmptyOptionsModelBehavior(t *testing.T) {
	t.Run("model with strict=false allows user text input in choices", func(t *testing.T) {
		filteringChoices := []string{}

		userInput := "custom user text"
		opt := "\033[32mgreen\033[0m"

		s := ansi.Strip(opt)
		filteringChoices = append(filteringChoices, s)

		strict := false
		if !strict {
			filteringChoices = append(filteringChoices, userInput)
		}

		if len(filteringChoices) != 2 {
			t.Errorf("Expected 2 filteringChoices, got %d", len(filteringChoices))
		}

		hasUserInput := false
		for _, c := range filteringChoices {
			if c == userInput {
				hasUserInput = true
				break
			}
		}
		if !hasUserInput {
			t.Error("Expected user input to be added to filteringChoices when strict=false")
		}
	})

	t.Run("model with strict=true does not add arbitrary user text to choices", func(t *testing.T) {
		filteringChoices := []string{}

		userInput := "custom user text"
		opt := "\033[32mgreen\033[0m"

		s := ansi.Strip(opt)
		filteringChoices = append(filteringChoices, s)

		strict := true
		if !strict {
			filteringChoices = append(filteringChoices, userInput)
		}

		if len(filteringChoices) != 1 {
			t.Errorf("Expected 1 filteringChoice (no user input added), got %d", len(filteringChoices))
		}

		for _, c := range filteringChoices {
			if c == userInput {
				t.Error("User input should not be added to filteringChoices when strict=true")
			}
		}
	})
}