/*
- [ ] Verify that the response body contains the expected JSON.
*/

/* Useful things:
Creating the request:
req := httptest.NewRequest(http.MethodGet, "/health", nil)


Creating the recorder:
recorder := httptest.NewRecorder()


Executing the handler:
healthHandler(recorder, req)


Values you can inspect:
recorder.Code
recorder.Header().Get("Content-Type")
recorder.Body.String()


Reporting a failed assertion:
t.Errorf("Expected %v, got %v", expected, actual)
*/

package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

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