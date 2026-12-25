package middleware

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestSecurityHeaders(t *testing.T) {
	/* dummy handler */
	called := false
	handler := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			called = true
		},
	)

	wrapped := SecurityHeaders(handler)

	tests := []struct {
		name	string
		expected	string
	}{
		{"X-Content-Type-Options", "nosniff"},
		{"X-Frame-Options", "DENY"},
		{"cache-control", "no-store"},
		{"Referrer-policy", "no-referrer"},
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()
	wrapped.ServeHTTP(recorder, req)

	if called != true {
		t.Errorf("Expected %v, got %v", true, called)
	}

	for _, tc := range tests {
		actual := recorder.Header().Get(tc.name)
		if actual != tc.expected {
			t.Errorf("Expected %v, got %v", tc.expected, actual)
		}
	}

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected %v, got %v", 200, recorder.Code)
	}
}