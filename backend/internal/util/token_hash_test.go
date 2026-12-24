package util

import (
	"testing"
)

func TestHashToken(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Standard token",
			input:    "test",
			expected: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HashToken(tt.input)
			if got != tt.expected {
				t.Errorf("HashToken(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}

	t.Run("Length check", func(t *testing.T) {
		got := HashToken("some token")
		if len(got) != 64 {
			t.Errorf("HashToken length = %d, want 64", len(got))
		}
	})

	t.Run("Stability check", func(t *testing.T) {
		input := "stable_token"
		hash1 := HashToken(input)
		hash2 := HashToken(input)
		if hash1 != hash2 {
			t.Errorf("HashToken is not stable: %q != %q", hash1, hash2)
		}
	})

	t.Run("Different inputs produce different hashes", func(t *testing.T) {
		hash1 := HashToken("token1")
		hash2 := HashToken("token2")
		if hash1 == hash2 {
			t.Errorf("HashToken collision: %q == %q", hash1, hash2)
		}
	})
}
