package domain

import "testing"

func TestNextClassName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "class 5 increments", input: "5R1", expected: "6R1"},
		{name: "class 6 ends cycle", input: "6G2", expected: ""},
		{name: "class 7 increments", input: "7H1", expected: "8H1"},
		{name: "class 8 increments", input: "8R3", expected: "9R3"},
		{name: "class 9 increments", input: "9G2", expected: "10G2"},
		{name: "class 10 ends cycle", input: "10R1", expected: ""},
		{name: "course continues in Q3", input: "12LK1", expected: "13LK1"},
		{name: "course ends with the Abitur", input: "13GK4", expected: ""},
		{name: "E-Phase ends in new choices", input: "ET1", expected: ""},
		{name: "number too large", input: "9999999999999999999999999999999R1", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NextClassName(tt.input)
			if got != tt.expected {
				t.Fatalf("NextClassName(%q) = %q, expected %q", tt.input, got, tt.expected)
			}
		})
	}
}
