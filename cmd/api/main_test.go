package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubDB struct{}
func (stubDB) Ping(context.Context) error { return nil }

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	recorder := httptest.NewRecorder()

	healthHandler(recorder, req)

	/* verify that status code is 200 */
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected %v, got %v", 200, recorder.Code)
	}

	/* verify that content type is application/json */
	expected_type := "application/json"
	if recorder.Header().Get("Content-Type") != expected_type {
		t.Errorf("Expected %v, got %v", expected_type, recorder.Header().Get("Content-Type"))
	}

	/* verify that response body has expected json */
	expected_body := `{"status": "ok"}`
	if recorder.Body.String() != expected_body {
		t.Errorf("Expected %v, got %v", expected_body, recorder.Body.String())
	}
}

func TestRouter(t *testing.T) {
	router := newRouter(stubDB{})

	tests := []struct {
		method   string
		path     string
		expected int
	}{
		{"GET", "/health", 200},
		{"POST", "/health", 405},
		{"GET", "/nonexistent", 404},
	}

	for _, tc := range tests {
		req := httptest.NewRequest(tc.method, tc.path, nil)

		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, req)

		if recorder.Code != tc.expected {
			t.Errorf("Expected %v, got %v", tc.expected, recorder.Code)
		}
	}
}
