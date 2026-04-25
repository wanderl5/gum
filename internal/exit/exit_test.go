package exit

import "testing"

func TestExitCodes(t *testing.T) {
	tests := []struct {
		name     string
		code     int
		expected int
	}{
		{"StatusTimeout", StatusTimeout, 124},
		{"StatusAborted", StatusAborted, 130},
		{"StatusCancelled", StatusCancelled, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.code != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, tt.code)
			}
		})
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
