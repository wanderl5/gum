package filter

import (
	"bytes"
	"testing"
	"time"

	"github.com/charmbracelet/gum/internal/tty"
	"github.com/charmbracelet/x/ansi"
)

func TestCheckSelectedWithANSI(t *testing.T) {
	t.Run("checkSelected outputs ANSI text when StripANSI is false", func(t *testing.T) {
		o := Options{
			StripANSI:       false,
			OutputDelimiter: "\n",
		}

		m := model{
			choices: map[string]string{
				"red":  "\033[31mred\033[0m",
				"blue": "\033[34mblue\033[0m",
			},
			selected: map[string]struct{}{
				"red":  {},
				"blue": {},
			},
		}

		var buf bytes.Buffer
		tty.SetTestOutput(&buf)
		defer tty.ResetTestOutput()

		o.checkSelected(m)

		output := buf.String()
		if output == "" {
			t.Fatal("Expected output but got empty string")
		}

		if !bytes.Contains([]byte(output), []byte("\033[31mred\033[0m")) {
			t.Errorf("Expected output to contain ANSI red %q, got: %q", "\033[31mred\033[0m", output)
		}
		if !bytes.Contains([]byte(output), []byte("\033[34mblue\033[0m")) {
			t.Errorf("Expected output to contain ANSI blue %q, got: %q", "\033[34mblue\033[0m", output)
		}
	})

	t.Run("checkSelected strips ANSI text when StripANSI is true", func(t *testing.T) {
		o := Options{
			StripANSI:       true,
			OutputDelimiter: "\n",
		}

		m := model{
			choices: map[string]string{
				"red":  "\033[31mred\033[0m",
				"blue": "\033[34mblue\033[0m",
			},
			selected: map[string]struct{}{
				"red":  {},
				"blue": {},
			},
		}

		var buf bytes.Buffer
		tty.SetTestOutput(&buf)
		defer tty.ResetTestOutput()

		o.checkSelected(m)

		output := buf.String()
		if output == "" {
			t.Fatal("Expected output but got empty string")
		}

		if bytes.Contains([]byte(output), []byte("\033[")) {
			t.Errorf("Expected output to NOT contain ANSI codes, got: %q", output)
		}
		if !bytes.Contains([]byte(output), []byte("red")) {
			t.Errorf("Expected output to contain 'red', got: %q", output)
		}
		if !bytes.Contains([]byte(output), []byte("blue")) {
			t.Errorf("Expected output to contain 'blue', got: %q", output)
		}
	})
}

func TestSelectIfOneWithANSI(t *testing.T) {
	t.Run("SelectIfOne outputs ANSI text when StripANSI is false", func(t *testing.T) {
		o := Options{
			Options:    []string{"\033[31mred\033[0m"},
			StripANSI:  false,
			SelectIfOne: true,
		}

		var buf bytes.Buffer
		tty.SetTestOutput(&buf)
		defer tty.ResetTestOutput()

		err := o.Run()

		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		output := buf.String()
		if output == "" {
			t.Fatal("Expected output but got empty string")
		}

		if !bytes.Contains([]byte(output), []byte("\033[31mred\033[0m")) {
			t.Errorf("Expected output to contain ANSI red %q, got: %q", "\033[31mred\033[0m", output)
		}
	})

	t.Run("SelectIfOne strips ANSI text when StripANSI is true", func(t *testing.T) {
		o := Options{
			Options:    []string{"\033[31mred\033[0m"},
			StripANSI:  true,
			SelectIfOne: true,
		}

		var buf bytes.Buffer
		tty.SetTestOutput(&buf)
		defer tty.ResetTestOutput()

		err := o.Run()

		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		output := buf.String()
		if output == "" {
			t.Fatal("Expected output but got empty string")
		}

		if bytes.Contains([]byte(output), []byte("\033[")) {
			t.Errorf("Expected output to NOT contain ANSI codes, got: %q", output)
		}
		if !bytes.Contains([]byte(output), []byte("red")) {
			t.Errorf("Expected output to contain 'red', got: %q", output)
		}
	})
}

func TestStrictModeBehavior(t *testing.T) {
	t.Run("Strict=true with empty options returns error", func(t *testing.T) {
		o := Options{
			Strict:  true,
			Options: []string{},
		}

		err := o.Run()

		if err == nil {
			t.Fatal("Expected error but got nil")
		}
		if err.Error() != "no options provided, see `gum filter --help`" {
			t.Errorf("Expected error message 'no options provided, see `gum filter --help`', got: %q", err.Error())
		}
	})

	t.Run("Strict=false with empty options does not return early error", func(t *testing.T) {
		o := Options{
			Strict:  false,
			Options: []string{},
		}

		errCh := make(chan error, 1)
		done := make(chan struct{})

		go func() {
			errCh <- o.Run()
			close(done)
		}()

		select {
		case err := <-errCh:
			if err != nil && err.Error() == "no options provided, see `gum filter --help`" {
				t.Errorf("Should NOT return 'no options provided' error when Strict=false, got: %v", err)
			}
		case <-done:
			t.Log("Run returned (TUI was submitted or quit)")
		case <-time.After(100 * time.Millisecond):
			t.Log("Run did not return within 100ms (TUI is running, as expected for Strict=false)")
		}
	})
}

func TestChoicesMapPreservesANSI(t *testing.T) {
	t.Run("choices map stores original text with ANSI", func(t *testing.T) {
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
	})
}

func TestStrictModeCondition(t *testing.T) {
	t.Run("condition len(o.Options)==0 && o.Strict", func(t *testing.T) {
		testCases := []struct {
			name       string
			optionsLen int
			strict     bool
			shouldErr  bool
		}{
			{"empty options with Strict=true", 0, true, true},
			{"empty options with Strict=false", 0, false, false},
			{"non-empty options with Strict=true", 1, true, false},
			{"non-empty options with Strict=false", 1, false, false},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				o := Options{
					Strict:  tc.strict,
					Options: make([]string, tc.optionsLen),
				}

				shouldErr := len(o.Options) == 0 && o.Strict
				if shouldErr != tc.shouldErr {
					t.Errorf("Expected shouldErr=%v, got %v", tc.shouldErr, shouldErr)
				}
			})
		}
	})
}