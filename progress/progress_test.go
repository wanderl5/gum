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
		{
			name:            "current equals total",
			total:           100,
			width:           40,
			current:         100,
			expectedWidth:   40,
			expectedPercent: 1.0,
		},
		{
			name:            "current just below total",
			total:           100,
			width:           40,
			current:         99,
			expectedWidth:   39,
			expectedPercent: 0.99,
		},
		{
			name:            "current just above zero",
			total:           100,
			width:           40,
			current:         1,
			expectedWidth:   0,
			expectedPercent: 0.01,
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
			name:     "single value with newline",
			input:    "50\n",
			expected: []int{50},
		},
		{
			name:     "single value without newline",
			input:    "50",
			expected: []int{50},
		},
		{
			name:     "zero value with newline",
			input:    "0\n",
			expected: []int{0},
		},
		{
			name:     "zero value without newline",
			input:    "0",
			expected: []int{0},
		},
		{
			name:     "negative value with newline",
			input:    "-10\n",
			expected: []int{-10},
		},
		{
			name:     "negative value without newline",
			input:    "-5",
			expected: []int{-5},
		},
		{
			name:     "multiple values with newlines",
			input:    "0\n25\n50\n75\n100\n",
			expected: []int{0, 25, 50, 75, 100},
		},
		{
			name:     "multiple values last without newline",
			input:    "0\n25\n50",
			expected: []int{0, 25, 50},
		},
		{
			name:     "values with carriage return",
			input:    "10\r20\r30\r",
			expected: []int{10, 20, 30},
		},
		{
			name:     "values with carriage return last without",
			input:    "10\r20\r30",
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
			name:     "empty lines skipped last without newline",
			input:    "\n10\n\n20",
			expected: []int{10, 20},
		},
		{
			name:     "large values",
			input:    "999999\n1000000",
			expected: []int{999999, 1000000},
		},
		{
			name:     "negative, zero, positive sequence",
			input:    "-10\n0\n10",
			expected: []int{-10, 0, 10},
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

func TestProgressReaderWhitespaceOnlyInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "only spaces",
			input: "   ",
		},
		{
			name:  "only newlines",
			input: "\n\n\n",
		},
		{
			name:  "spaces and newlines",
			input: "  \n  \n",
		},
		{
			name:  "only tabs",
			input: "\t\t",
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

			if len(results) != 0 {
				t.Errorf("expected 0 results for whitespace-only input, got %d: %v", len(results), results)
			}
		})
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
		{
			name:     "non-numeric without newline",
			input:    "abc",
			expected: []int{0},
		},
		{
			name:     "numeric followed by non-numeric without newline",
			input:    "10\nabc",
			expected: []int{10, 0},
		},
		{
			name:     "partial numeric like '123abc'",
			input:    "123abc\n",
			expected: []int{0},
		},
		{
			name:     "decimal numbers (not integers)",
			input:    "1.5\n2.0\n",
			expected: []int{0, 0},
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

func TestRenderOutputStructure(t *testing.T) {
	tests := []struct {
		name            string
		options         Options
		current         int
		expectedBarLen  int
		hasSuffix       bool
	}{
		{
			name: "default options 50%",
			options: Options{
				Total:       100,
				Width:       40,
				ShowPercent: true,
				ShowCounts:  true,
			},
			current:        50,
			expectedBarLen: 42,
			hasSuffix:      true,
		},
		{
			name: "0% progress",
			options: Options{
				Total:       100,
				Width:       40,
				ShowPercent: true,
				ShowCounts:  true,
			},
			current:        0,
			expectedBarLen: 42,
			hasSuffix:      true,
		},
		{
			name: "100% progress",
			options: Options{
				Total:       100,
				Width:       40,
				ShowPercent: true,
				ShowCounts:  true,
			},
			current:        100,
			expectedBarLen: 42,
			hasSuffix:      true,
		},
		{
			name: "no suffix",
			options: Options{
				Total:       100,
				Width:       40,
				ShowPercent: false,
				ShowCounts:  false,
			},
			current:        50,
			expectedBarLen: 42,
			hasSuffix:      false,
		},
		{
			name: "only percent",
			options: Options{
				Total:       100,
				Width:       40,
				ShowPercent: true,
				ShowCounts:  false,
			},
			current:        50,
			expectedBarLen: 42,
			hasSuffix:      true,
		},
		{
			name: "only counts",
			options: Options{
				Total:       100,
				Width:       40,
				ShowPercent: false,
				ShowCounts:  true,
			},
			current:        50,
			expectedBarLen: 42,
			hasSuffix:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(tt.options)
			output := m.render(tt.current)

			if len(output) < tt.expectedBarLen {
				t.Errorf("expected output at least %d chars, got %d: %q", tt.expectedBarLen, len(output), output)
			}

			if !strings.Contains(output, leftChar) || !strings.Contains(output, rightChar) {
				t.Errorf("expected output to contain border chars, got: %q", output)
			}

			if tt.hasSuffix {
				if tt.options.ShowPercent && !strings.Contains(output, "%") {
					t.Errorf("expected output to contain '%%', got: %q", output)
				}
				if tt.options.ShowCounts && !strings.Contains(output, "/") {
					t.Errorf("expected output to contain '/', got: %q", output)
				}
			}
		})
	}
}

func TestRenderNoTTY(t *testing.T) {
	tests := []struct {
		name        string
		options     Options
		current     int
		expected    string
	}{
		{
			name:     "0%",
			options:  Options{Total: 100, Width: 40},
			current:  0,
			expected: "  0%",
		},
		{
			name:     "50%",
			options:  Options{Total: 100, Width: 40},
			current:  50,
			expected: " 50%",
		},
		{
			name:     "100%",
			options:  Options{Total: 100, Width: 40},
			current:  100,
			expected: "100%",
		},
		{
			name:     "over 100%",
			options:  Options{Total: 100, Width: 40},
			current:  150,
			expected: "100%",
		},
		{
			name:     "negative",
			options:  Options{Total: 100, Width: 40},
			current:  -10,
			expected: "  0%",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(tt.options)
			output := m.renderNoTTY(tt.current)

			if output != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, output)
			}
		})
	}
}
