package exit

import (
	"errors"
	"testing"
)

func TestExitCodesAreDistinct(t *testing.T) {
	codes := map[int]string{
		StatusTimeout:   "StatusTimeout",
		StatusAborted:   "StatusAborted",
		StatusCancelled: "StatusCancelled",
		0:               "Success",
		1:               "GeneralError",
	}

	for code, name := range codes {
		for otherCode, otherName := range codes {
			if code != otherCode && name != otherName {
				if code == otherCode {
					t.Errorf("%s (%d) conflicts with %s (%d)", name, code, otherName, otherCode)
				}
			}
		}
	}
}

func TestExitCodesSemantics(t *testing.T) {
	if StatusTimeout != 124 {
		t.Errorf("StatusTimeout should be 124 (standard timeout exit code), got %d", StatusTimeout)
	}

	if StatusAborted != 130 {
		t.Errorf("StatusAborted should be 130 (SIGINT/ctrl+c shell convention), got %d", StatusAborted)
	}

	if StatusCancelled == 0 {
		t.Error("StatusCancelled should not be 0 (reserved for success)")
	}

	if StatusCancelled == 1 {
		t.Error("StatusCancelled should not be 1 (reserved for general errors)")
	}

	if StatusCancelled == StatusTimeout {
		t.Error("StatusCancelled should not equal StatusTimeout")
	}

	if StatusCancelled == StatusAborted {
		t.Error("StatusCancelled should not equal StatusAborted")
	}
}

func TestErrExit(t *testing.T) {
	tests := []struct {
		name     string
		code     ErrExit
		expected string
	}{
		{"exit 0", ErrExit(0), "exit 0"},
		{"exit 1", ErrExit(1), "exit 1"},
		{"exit 2", ErrExit(2), "exit 2"},
		{"exit 124", ErrExit(124), "exit 124"},
		{"exit 130", ErrExit(130), "exit 130"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.code.Error() != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, tt.code.Error())
			}
		})
	}
}

func TestErrExitImplementsError(t *testing.T) {
	var err error = ErrExit(StatusCancelled)

	if err == nil {
		t.Error("ErrExit should implement error interface")
	}

	_ = err.Error()
}

func TestErrorsAsWithErrExit(t *testing.T) {
	originalErr := ErrExit(StatusCancelled)
	var target ErrExit

	if !errors.As(originalErr, &target) {
		t.Error("errors.As should recognize ErrExit type")
	}

	if target != StatusCancelled {
		t.Errorf("expected target to be %d, got %d", StatusCancelled, target)
	}
}

func TestErrorsAsWithDifferentExitCodes(t *testing.T) {
	testCases := []struct {
		name string
		code ErrExit
	}{
		{"StatusCancelled", ErrExit(StatusCancelled)},
		{"StatusAborted", ErrExit(StatusAborted)},
		{"StatusTimeout", ErrExit(StatusTimeout)},
		{"Custom code 42", ErrExit(42)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var target ErrExit
			if !errors.As(tc.code, &target) {
				t.Errorf("errors.As should recognize ErrExit type for %s", tc.name)
			}
			if target != tc.code {
				t.Errorf("expected target to be %d, got %d", tc.code, target)
			}
		})
	}
}

func TestErrorsAsDoesNotMatchNonErrExit(t *testing.T) {
	regularErr := errors.New("regular error")
	var target ErrExit

	if errors.As(regularErr, &target) {
		t.Error("errors.As should not match regular error as ErrExit")
	}
}

func TestErrExitToIntConversion(t *testing.T) {
	testCases := []struct {
		name     string
		code     ErrExit
		expected int
	}{
		{"StatusCancelled", ErrExit(StatusCancelled), StatusCancelled},
		{"StatusAborted", ErrExit(StatusAborted), StatusAborted},
		{"StatusTimeout", ErrExit(StatusTimeout), StatusTimeout},
		{"Success", ErrExit(0), 0},
		{"GeneralError", ErrExit(1), 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := int(tc.code)
			if result != tc.expected {
				t.Errorf("expected int conversion to be %d, got %d", tc.expected, result)
			}
		})
	}
}
