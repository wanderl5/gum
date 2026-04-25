package exit

import "testing"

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
