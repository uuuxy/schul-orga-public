package util

import (
	"testing"
)

func TestMaskIP(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Empty IP", "", ""},
		{"Localhost", "127.0.0.1", "127.0.0.1"},
		{"Localhost IPv6", "::1", "::1"},
		{"IPv4 Classic", "192.168.1.100", "192.168.1.***"},
		{"IPv4 Short", "10.0.0.1", "10.0.0.***"},
		{"IPv6 Address", "2001:db8::1", "ipv6-masked"},
		{"Invalid IP", "not-an-ip", "ip-masked"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskIP(tt.input)
			if got != tt.expected {
				t.Errorf("MaskIP(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
