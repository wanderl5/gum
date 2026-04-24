package progress

import (
	"io"
	"strings"
	"testing"
)

func TestCalculateProgress(t *testing.T) {
	tests := []struct {
		name            string
		total           int
		width           int
		current         int
		expectedWidth   int
		expectedPercent float64
	}{
		{
			name:            "0% progress",
			total:           100,
			width:           40,
			current:         0,
			expectedWidth:   0,
			expectedPercent: 0.0,
		},
		{
			name:            "50% progress",
			total:           100,
			width:           40,
			current:         50,
			expectedWidth:   20,
			expectedPercent: 0.5,
		},
		{
			name:            "100% progress",
			total:           100,
			width:           40,
			current:         100,
			expectedWidth:   40,
			expectedPercent: 1.0,
		},
		{
			name:            "over 100% progress",
			total:           100,
			width:           40,
			current:         150,
			expectedWidth:   40,
			expectedPercent: 1.0,
		},
		{
			name:            "negative progress",
			total:           100,
			width:           40,
			current:         -10,
			expectedWidth:   0,
			expectedPercent: 0.0,
		},
		{
			name:            "zero total",
			total:           0,
			width:           40,
			current:         50,
			expectedWidth:   0,
			expectedPercent: 0.0,
		},
		{
			name:            "negative total",
			total:           -10,
			width:           40,
			current:         50,
			expectedWidth:   0,
			expectedPercent: 0.0,
		},
		{
			name:            "25% with different width",
			total:           100,
			width:           20,
			current:         25,
			expectedWidth:   5,
			expectedPercent: 0.25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := Options{
				Total: tt.total,
				Width: tt.width,
			}
			m := newModel(options)
			width, percent := m.calculateProgress(tt.current)

			if width != tt.expectedWidth {
				t.Errorf("expected width %d, got %d", tt.expectedWidth, width)
			}

			if percent != tt.expectedPercent {
				t.Errorf("expected percent %f, got %f", tt.expectedPercent, percent)
			}
		})
	}
}

func TestProgressReader(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []int
	}{
		{
			name:     "single value",
			input:    "50\n",
			expected: []int{50},
		},
		{
			name:     "multiple values",
			input:    "0\n25\n50\n75\n100\n",
			expected: []int{0, 25, 50, 75, 100},
		},
		{
			name:     "values with carriage return",
			input:    "10\r20\r30\r",
			expected: []int{10, 20, 30},
		},
		{
			name:     "values with mixed line endings",
			input:    "1\n2\r3\r\n",
			expected: []int{1, 2, 3},
		},
		{
			name:     "empty lines skipped",
			input:    "\n10\n\n20\n",
			expected: []int{10, 20},
		},
		{
			name:     "no trailing newline",
			input:    "50",
			expected: []int{50},
		},
		{
			name:     "negative values",
			input:    "-10\n0\n10\n",
			expected: []int{-10, 0, 10},
		},
		{
			name:     "large values",
			input:    "999999\n1000000\n",
			expected: []int{999999, 1000000},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := NewProgressReader(strings.NewReader(tt.input))
			var results []int

			for {
				val, err := reader.ReadProgress()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				results = append(results, val)
			}

			if len(results) != len(tt.expected) {
				t.Errorf("expected %d results, got %d. expected: %v, got: %v",
					len(tt.expected), len(results), tt.expected, results)
				return
			}

			for i, expected := range tt.expected {
				if results[i] != expected {
					t.Errorf("result %d: expected %d, got %d", i, expected, results[i])
				}
			}
		})
	}
}

func TestProgressReaderEmptyInput(t *testing.T) {
	reader := NewProgressReader(strings.NewReader(""))
	_, err := reader.ReadProgress()
	if err != io.EOF {
		t.Errorf("expected EOF for empty input, got %v", err)
	}
}

func TestProgressReaderNonNumericInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []int
	}{
		{
			name:     "non-numeric values return 0",
			input:    "abc\n10\ndef\n",
			expected: []int{0, 10, 0},
		},
		{
			name:     "mixed numeric and non-numeric",
			input:    "5\nhello\n15\nworld\n25\n",
			expected: []int{5, 0, 15, 0, 25},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := NewProgressReader(strings.NewReader(tt.input))
			var results []int

			for {
				val, err := reader.ReadProgress()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				results = append(results, val)
			}

			if len(results) != len(tt.expected) {
				t.Errorf("expected %d results, got %d. expected: %v, got: %v",
					len(tt.expected), len(results), tt.expected, results)
				return
			}

			for i, expected := range tt.expected {
				if results[i] != expected {
					t.Errorf("result %d: expected %d, got %d", i, expected, results[i])
				}
			}
		})
	}
}
