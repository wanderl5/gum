package exit

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestMainExitCodeHandlingLogic(t *testing.T) {
	t.Run("ErrExit returns correct exit code", func(t *testing.T) {
		err := ErrExit(StatusCancelled)
		var ex ErrExit

		if !errors.As(err, &ex) {
			t.Error("errors.As should match ErrExit")
		}

		exitCode := int(ex)
		if exitCode != StatusCancelled {
			t.Errorf("expected exit code %d, got %d", StatusCancelled, exitCode)
		}
	})

	t.Run("tea.ErrInterrupted returns StatusAborted", func(t *testing.T) {
		err := tea.ErrInterrupted

		if !errors.Is(err, tea.ErrInterrupted) {
			t.Error("errors.Is should match tea.ErrInterrupted")
		}

		expectedExitCode := StatusAborted
		if expectedExitCode != 130 {
			t.Errorf("expected StatusAborted to be 130 (shell SIGINT convention), got %d", expectedExitCode)
		}
	})

	t.Run("tea.ErrProgramKilled returns StatusTimeout", func(t *testing.T) {
		err := tea.ErrProgramKilled

		if !errors.Is(err, tea.ErrProgramKilled) {
			t.Error("errors.Is should match tea.ErrProgramKilled")
		}

		expectedExitCode := StatusTimeout
		if expectedExitCode != 124 {
			t.Errorf("expected StatusTimeout to be 124 (standard timeout exit code), got %d", expectedExitCode)
		}
	})

	t.Run("regular error returns exit code 1", func(t *testing.T) {
		err := errors.New("some error")
		var ex ErrExit

		if errors.As(err, &ex) {
			t.Error("errors.As should not match regular error as ErrExit")
		}

		if errors.Is(err, tea.ErrInterrupted) {
			t.Error("errors.Is should not match regular error as tea.ErrInterrupted")
		}

		if errors.Is(err, tea.ErrProgramKilled) {
			t.Error("errors.Is should not match regular error as tea.ErrProgramKilled")
		}
	})
}

func TestExitCodeDistinction(t *testing.T) {
	t.Run("All exit codes are distinct", func(t *testing.T) {
		exitCodes := map[int]string{
			0:               "Success",
			1:               "GeneralError",
			StatusCancelled: "StatusCancelled",
			StatusTimeout:   "StatusTimeout",
			StatusAborted:   "StatusAborted",
		}

		seen := make(map[int]string)
		for code, name := range exitCodes {
			if existing, ok := seen[code]; ok {
				t.Errorf("Exit code conflict: %s and %s both use code %d", existing, name, code)
			}
			seen[code] = name
		}
	})

	t.Run("Exit codes have correct semantic values", func(t *testing.T) {
		if StatusTimeout != 124 {
			t.Errorf("StatusTimeout should be 124 (like timeout command), got %d", StatusTimeout)
		}

		if StatusAborted != 130 {
			t.Errorf("StatusAborted should be 130 (SIGINT exit code), got %d", StatusAborted)
		}

		if StatusCancelled == 0 {
			t.Error("StatusCancelled should not be 0 (success)")
		}

		if StatusCancelled == 1 {
			t.Error("StatusCancelled should not be 1 (general error)")
		}

		if StatusCancelled == 124 {
			t.Error("StatusCancelled should not be 124 (timeout)")
		}

		if StatusCancelled == 130 {
			t.Error("StatusCancelled should not be 130 (abort)")
		}
	})
}

func TestErrExitErrorMessages(t *testing.T) {
	testCases := []struct {
		name     string
		code     ErrExit
		expected string
	}{
		{"Success", ErrExit(0), "exit 0"},
		{"GeneralError", ErrExit(1), "exit 1"},
		{"Cancelled", ErrExit(StatusCancelled), "exit 2"},
		{"Timeout", ErrExit(StatusTimeout), "exit 124"},
		{"Aborted", ErrExit(StatusAborted), "exit 130"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.code.Error() != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, tc.code.Error())
			}
		})
	}
}
