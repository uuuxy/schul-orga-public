package util

import (
	"testing"
)

func TestNormalizeClass(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Standard class",
			input:    "10a",
			expected: "10a",
		},
		{
			name:     "Class with leading zero",
			input:    "05b",
			expected: "5b",
		},
		{
			name:     "Class with multiple leading zeros",
			input:    "006a",
			expected: "6a",
		},
		{
			name:     "Class with spaces",
			input:    "  7c  ",
			expected: "7c",
		},
		{
			name:     "Class mixed case",
			input:    "8D",
			expected: "8D", // Assuming case isn't changed, just trimmed/normalized
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Multiple classes",
			input:    "05a, 06b",
			expected: "5a, 6b",
		},
		{
			name:     "Multiple classes with irregular spacing",
			input:    " 05a ,  06b ",
			expected: "5a, 6b",
		},
		{
			name:     "Zero",
			input:    "0",
			expected: "0",
		},
		{
			name:     "Double Zero",
			input:    "00",
			expected: "0",
		},
		{
			name:     "Zero followed by letter",
			input:    "0a",
			expected: "0a",
		},
		{
			name:     "Double Zero followed by letter",
			input:    "00a",
			expected: "0a",
		},
		{
			name:     "Leading zero followed by non-digit",
			input:    "0k",
			expected: "0k",
		},
		{
			name:     "Decimal",
			input:    "0.5",
			expected: "0.5",
		},
		{
			name:     "Leading zero then non-zero digit",
			input:    "01",
			expected: "1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeClass(tt.input)
			if got != tt.expected {
				t.Errorf("NormalizeClass(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
