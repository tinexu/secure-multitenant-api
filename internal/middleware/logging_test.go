package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResponseRecorderWriteHeader(t *testing.T) {
	/* initialize recorder */
	recorder := httptest.NewRecorder()

	rr := &responseRecorder{
		ResponseWriter: recorder,
		statusCode:     http.StatusOK,
	}

	rr.WriteHeader(http.StatusForbidden)

	if rr.statusCode != http.StatusForbidden {
		t.Errorf("Expected %v, got %v", http.StatusForbidden, rr.statusCode)
	}

	if recorder.Code != http.StatusForbidden {
		t.Errorf("Expected %v, got %v", http.StatusForbidden, recorder.Code)
	}

	if !rr.WroteHeader {
		t.Errorf("Expected %v, got %v", true, rr.WroteHeader)
	}
}

func TestResponseRecorderRepeatedHeader(t *testing.T) {
	/* initialize recorder */
	recorder := httptest.NewRecorder()

	rr := &responseRecorder{
		ResponseWriter: recorder,
		statusCode:     http.StatusOK,
	}

	rr.WriteHeader(http.StatusForbidden)
	rr.WriteHeader(http.StatusOK)

	if rr.statusCode != http.StatusForbidden {
		t.Errorf("Expected %v, got %v", http.StatusForbidden, rr.statusCode)
	}

	if recorder.Code != http.StatusForbidden {
		t.Errorf("Expected %v, got %v", http.StatusForbidden, recorder.Code)
	}
}

func TestResponseRecorderWrite(t *testing.T) {
	/* initialize recorder */
	recorder := httptest.NewRecorder()

	rr := &responseRecorder{
		ResponseWriter: recorder,
		statusCode:     http.StatusOK,
	}

	n, err := rr.Write([]byte("Hello"))

	if err != nil {
		t.Fatalf("Unexpected write error: %v", err)
	}

	if n != 5 {
		t.Errorf("Expected %v, got %v", 5, n)
	}

	if rr.statusCode != http.StatusOK {
		t.Errorf("Expected %v, got %v", http.StatusOK, rr.statusCode)
	}

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected %v, got %v", http.StatusOK, recorder.Code)
	}

	if !rr.WroteHeader {
		t.Errorf("Expected %v, got %v", true, rr.WroteHeader)
	}

	if recorder.Body.String() != "Hello" {
		t.Errorf("Expected %v, got %v", "Hello", recorder.Body.String())
	}
}
