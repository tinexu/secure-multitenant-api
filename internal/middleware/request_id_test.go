package middleware

import (
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestID(t *testing.T) {
	/* dummy handler */
	called := false
	req_id := ""
	handler := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			called = true
			req_id = GetRequestID(r.Context())
		},
	)

	wrapped := RequestID(handler)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()
	wrapped.ServeHTTP(recorder, req)

	if !called {
		t.Fatal("Underlying handler was not called")
	}

	/* check that response header is nonempty */
	if req_id == "" {
		t.Fatal("Request ID is empty")
		return
	}

	actual := recorder.Header().Get("X-Request-ID")
	if actual != req_id {
		t.Errorf("Expected %v, got %v", req_id, actual)
	}

	/* for test that two requests receive different IDs */
	req2 := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder2 := httptest.NewRecorder()
	wrapped.ServeHTTP(recorder2, req2)
	actual2 := recorder2.Header().Get("X-Request-ID")

	if actual == actual2 {
		t.Error("Separate requests received identical IDs")
	}

	/* test that client provided IDs aren't trusted */
	req3 := httptest.NewRequest(http.MethodGet, "/health", nil)
	/* sets client supplied id */
	req3.Header.Set("X-Request-ID", "client-supplied-id")
	recorder3 := httptest.NewRecorder()
	wrapped.ServeHTTP(recorder3, req3)
	actual3 := recorder3.Header().Get("X-Request-ID")

	if actual3 == "client-supplied-id" {
		t.Error("Client provided ID was trusted")
	}

	for _, id := range []string{actual, actual2, actual3} {
		if len(id) != 32 {
			t.Errorf("Invalid request ID length: %d", len(id))
		}

		if _, err := hex.DecodeString(id); err != nil {
			t.Error("Request ID is not valid hexadecimal")
		}
	}
}
