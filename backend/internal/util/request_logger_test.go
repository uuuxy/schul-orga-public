package util

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSlogRequestLogger(t *testing.T) {
	vorher := slog.Default()
	defer slog.SetDefault(vorher)

	tests := []struct {
		name          string
		method        string
		path          string
		handlerStatus int
		expectedLogs  []string
		unexpectedLog string
		expectNoLog   bool
	}{
		{
			name:          "Normal request logs at info level",
			method:        "GET",
			path:          "/api/users",
			handlerStatus: http.StatusOK,
			expectedLogs:  []string{`"level":"INFO"`, `"status":200`, `"method":"GET"`, `"path":"/api/users"`, `"client_ip":"192.168.1.***"`},
		},
		{
			name:          "Client error logs at warn level",
			method:        "POST",
			path:          "/api/login",
			handlerStatus: http.StatusBadRequest,
			expectedLogs:  []string{`"level":"WARN"`, `"status":400`},
		},
		{
			name:          "Server error logs at error level",
			method:        "GET",
			path:          "/api/data",
			handlerStatus: http.StatusInternalServerError,
			expectedLogs:  []string{`"level":"ERROR"`, `"status":500`},
		},
		{
			name:          "Skips health check /api/health",
			method:        "GET",
			path:          "/api/health",
			handlerStatus: http.StatusOK,
			expectNoLog:   true,
		},
		{
			name:          "Skips program files",
			method:        "GET",
			path:          "/_app/immutable/chunks/a1.js",
			handlerStatus: http.StatusOK,
			expectNoLog:   true,
		},
		{
			name:          "Logs a missing program file",
			method:        "GET",
			path:          "/_app/immutable/chunks/alt.js",
			handlerStatus: http.StatusNotFound,
			expectedLogs:  []string{`"level":"WARN"`, `"status":404`},
		},
		{
			name:          "Redacts /api/tasks/approve/ task ID for POST",
			method:        "POST",
			path:          "/api/tasks/approve/12345",
			handlerStatus: http.StatusOK,
			expectedLogs:  []string{`"path":"/api/tasks/approve/[REDACTED]"`},
			unexpectedLog: "12345",
		},
		{
			name:          "Redacts /api/tasks/track/ task ID for GET",
			method:        "GET",
			path:          "/api/tasks/track/abcdef",
			handlerStatus: http.StatusOK,
			expectedLogs:  []string{`"path":"/api/tasks/track/[REDACTED]"`},
			unexpectedLog: "abcdef",
		},
		{
			name:          "Redacts for other methods too (e.g. PUT)",
			method:        "PUT",
			path:          "/api/tasks/approve/12345",
			handlerStatus: http.StatusOK,
			expectedLogs:  []string{`"path":"/api/tasks/approve/[REDACTED]"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			handlerOpts := &slog.HandlerOptions{
				Level: slog.LevelDebug,
			}
			slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, handlerOpts)))

			mockHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.handlerStatus)
			})

			middleware := SlogRequestLogger(false)(mockHandler)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.RemoteAddr = "192.168.1.100:1234"

			rr := httptest.NewRecorder()

			middleware.ServeHTTP(rr, req)

			if rr.Code != tt.handlerStatus {
				t.Errorf("expected status %d, got %d", tt.handlerStatus, rr.Code)
			}

			logOutput := buf.String()

			if tt.expectNoLog {
				if logOutput != "" {
					t.Errorf("expected no log output, got %q", logOutput)
				}
				return
			}

			for _, expectedLog := range tt.expectedLogs {
				if !strings.Contains(logOutput, expectedLog) {
					t.Errorf("expected log output to contain %q, but got %q", expectedLog, logOutput)
				}
			}

			if tt.unexpectedLog != "" && strings.Contains(logOutput, tt.unexpectedLog) {
				t.Errorf("expected log output to NOT contain %q, but got %q", tt.unexpectedLog, logOutput)
			}
		})
	}
}

func TestSlogRequestLoggerTrustProxy(t *testing.T) {
	vorher := slog.Default()
	defer slog.SetDefault(vorher)

	var buf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))

	mockHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	middleware := SlogRequestLogger(true)(mockHandler)

	req := httptest.NewRequest("GET", "/api/users", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	rr := httptest.NewRecorder()
	middleware.ServeHTTP(rr, req)

	logOutput := buf.String()
	if !strings.Contains(logOutput, "203.0.113") {
		t.Errorf("expected forwarded client IP in log with trustProxy=true, got %q", logOutput)
	}
}

func TestStatusRecorder(t *testing.T) {
	rr := httptest.NewRecorder()
	sr := &statusRecorder{ResponseWriter: rr, statusCode: http.StatusOK}

	if sr.statusCode != http.StatusOK {
		t.Errorf("expected default status code 200, got %d", sr.statusCode)
	}

	sr.WriteHeader(http.StatusCreated)
	if sr.statusCode != http.StatusCreated {
		t.Errorf("expected status code 201, got %d", sr.statusCode)
	}

	if rr.Code != http.StatusCreated {
		t.Errorf("expected ResponseWriter status 201, got %d", rr.Code)
	}
}
