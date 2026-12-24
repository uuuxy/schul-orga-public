package api

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBodyLimit(t *testing.T) {
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	})

	maxBytes := int64(10)
	exemptedPaths := []string{"/upload"}
	handler := BodyLimit(maxBytes, exemptedPaths)(testHandler)

	tests := []struct {
		name           string
		contentType    string
		path           string
		bodySize       int
		expectedStatus int
	}{
		{
			name:           "JSON within limit",
			contentType:    "application/json",
			path:           "/",
			bodySize:       5,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "JSON exceeding limit",
			contentType:    "application/json",
			path:           "/",
			bodySize:       15,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "Non-JSON exceeding limit",
			contentType:    "text/plain",
			path:           "/",
			bodySize:       15,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "Multipart exceeding limit but exempted path",
			contentType:    "multipart/form-data; boundary=something",
			path:           "/upload",
			bodySize:       15,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Multipart exceeding limit and NOT exempted path",
			contentType:    "multipart/form-data; boundary=something",
			path:           "/login", // Not in exemptedPaths
			bodySize:       15,
			expectedStatus: http.StatusRequestEntityTooLarge, // Security Fix Check
		},
		{
			name:           "JSON with charset exceeding limit",
			contentType:    "application/json; charset=utf-8",
			path:           "/",
			bodySize:       15,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "JSON exact limit",
			contentType:    "application/json",
			path:           "/",
			bodySize:       10,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := bytes.Repeat([]byte("a"), tt.bodySize)
			req := httptest.NewRequest("POST", tt.path, bytes.NewReader(body))
			req.Header.Set("Content-Type", tt.contentType)

			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v",
					rr.Code, tt.expectedStatus)
			}
		})
	}
}
