package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockDB struct {
	err error
}

func (m mockDB) Ping(ctx context.Context) error {
	return m.err
}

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
	router := newRouter(mockDB{err: nil})

	tests := []struct {
		method   string
		path     string
		expected int
	}{
		{"GET", "/health", 200},
		{"POST", "/health", 405},
		{"GET", "/nonexistent", 404},
		{"GET", "/ready", 200},
		{"POST", "/ready", 405},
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

func TestReadinessSuccess(t *testing.T) {
	handler := readinessHandler(mockDB{err: nil})

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	recorder := httptest.NewRecorder()

	handler(recorder, req)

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
	expected_body := `{"status": "ready"}`
	if recorder.Body.String() != expected_body {
		t.Errorf("Expected %v, got %v", expected_body, recorder.Body.String())
	}
}

func TestReadinessFailure(t *testing.T) {
	handler := readinessHandler(mockDB{err: errors.New("database unavailable")})

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	recorder := httptest.NewRecorder()

	handler(recorder, req)

	/* verify that status code is 200 */
	if recorder.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected %v, got %v", 503, recorder.Code)
	}

	/* verify that content type is application/json */
	expected_type := "text/plain; charset=utf-8"
	if recorder.Header().Get("Content-Type") != expected_type {
		t.Errorf("Expected %v, got %v", expected_type, recorder.Header().Get("Content-Type"))
	}

	/* verify that response body has expected json */
	expected_body := "Service Unavailable\n"
	if recorder.Body.String() != expected_body {
		t.Errorf("Expected %v, got %v", expected_body, recorder.Body.String())
	}
}
