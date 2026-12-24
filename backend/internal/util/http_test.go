package util

import (
	"net/http"
	"testing"
)

func TestGetClientIP(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		trustProxy bool
		expected   string
	}{
		{
			name:       "hinter dem Proxy: die Adresse, die er nennt",
			headers:    map[string]string{"X-Forwarded-For": "203.0.113.7"},
			remoteAddr: "192.168.1.1:12345",
			trustProxy: true,
			expected:   "203.0.113.7",
		},
		{
			name:       "mitgebrachte Adressen zählen nicht",
			headers:    map[string]string{"X-Forwarded-For": "1.2.3.4, 203.0.113.7", "X-Real-IP": "5.6.7.8"},
			remoteAddr: "192.168.1.1:12345",
			trustProxy: true,
			expected:   "203.0.113.7",
		},
		{
			name:       "ohne Kopf die Adresse der Verbindung",
			headers:    map[string]string{"X-Real-IP": "5.6.7.8"},
			remoteAddr: "192.168.1.1:12345",
			trustProxy: true,
			expected:   "192.168.1.1",
		},
		{
			name:       "ohne Proxy zählt kein Kopf",
			headers:    map[string]string{"X-Forwarded-For": "203.0.113.7", "X-Real-IP": "5.6.7.8"},
			remoteAddr: "192.168.1.1:12345",
			trustProxy: false,
			expected:   "192.168.1.1",
		},
		{
			name:       "RemoteAddr containing IPv4 and port",
			headers:    map[string]string{},
			remoteAddr: "203.0.113.1:8080",
			trustProxy: false,
			expected:   "203.0.113.1",
		},
		{
			name:       "RemoteAddr as IPv6 with brackets and port",
			headers:    map[string]string{},
			remoteAddr: "[2001:db8::1]:8080",
			trustProxy: false,
			expected:   "2001:db8::1",
		},
		{
			name:       "RemoteAddr as pure IPv4 without port",
			headers:    map[string]string{},
			remoteAddr: "198.51.100.1",
			trustProxy: false,
			expected:   "198.51.100.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", "/", nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			req.RemoteAddr = tt.remoteAddr

			got := GetClientIP(req, tt.trustProxy)
			if got != tt.expected {
				t.Errorf("GetClientIP() = %q, want %q", got, tt.expected)
			}
		})
	}
}
