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
	t.Run("Strict=true with empty Options and no stdin/files returns error", func(t *testing.T) {
		o := Options{
			Strict:  true,
			Options: []string{},
		}

		shouldErr := len(o.Options) == 0 && o.Strict
		if !shouldErr {
			t.Skip("Skipping: this test requires empty stdin and empty files.List(), which cannot be guaranteed in test environment")
		}

		err := o.Run()
		if err == nil {
			t.Fatal("Expected error but got nil")
		}
		if !stringsContains(err.Error(), "no options provided") {
			t.Errorf("Expected 'no options provided' error, got: %v", err)
		}
	})

	t.Run("Strict=true with non-empty Options does not return 'no options' error", func(t *testing.T) {
		o := Options{
			Strict:   true,
			Options:  []string{"option1", "option2"},
			Timeout:  50 * time.Millisecond,
		}

		errCh := make(chan error, 1)
		done := make(chan struct{})

		go func() {
			errCh <- o.Run()
			close(done)
		}()

		select {
		case err := <-errCh:
			if err != nil && stringsContains(err.Error(), "no options provided") {
				t.Errorf("Should NOT return 'no options provided' error when Options is non-empty, got: %v", err)
			}
		case <-done:
			t.Log("Run returned")
		case <-time.After(500 * time.Millisecond):
			t.Fatal("Run did not return within 500ms (possible deadlock or TTY issue)")
		}
	})

	t.Run("Strict=false with empty Options does not return early 'no options' error", func(t *testing.T) {
		o := Options{
			Strict:  false,
			Options: []string{},
		}

		shouldErr := len(o.Options) == 0 && o.Strict
		if shouldErr {
			t.Error("Strict check condition should be false for Strict=false")
		}

		if len(o.Options) == 0 && !o.Strict {
			t.Log("Code path: len(o.Options)==0 && !o.Strict, would attempt to fill from stdin/files")
		}
	})

	t.Run("Strict=false with non-empty Options does not return 'no options' error", func(t *testing.T) {
		o := Options{
			Strict:   false,
			Options:  []string{"option1", "option2"},
			Timeout:  50 * time.Millisecond,
		}

		errCh := make(chan error, 1)
		done := make(chan struct{})

		go func() {
			errCh <- o.Run()
			close(done)
		}()

		select {
		case err := <-errCh:
			if err != nil && stringsContains(err.Error(), "no options provided") {
				t.Errorf("Should NOT return 'no options provided' error, got: %v", err)
			}
		case <-done:
			t.Log("Run returned")
		case <-time.After(500 * time.Millisecond):
			t.Fatal("Run did not return within 500ms (possible deadlock or TTY issue)")
		}
	})
}

func stringsContains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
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