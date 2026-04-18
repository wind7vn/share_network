package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPExecutor_Do(t *testing.T) {
	// Create a test HTTP server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test") != "valid" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("mock-http-response"))
	}))
	defer ts.Close()

	executor := NewHTTPExecutor()

	headers := map[string]string{
		"X-Test": "valid",
	}

	statusCode, _, body, err := executor.Do("GET", ts.URL, headers, "")
	if err != nil {
		t.Fatalf("Executor Do failed: %v", err)
	}

	if statusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", statusCode)
	}

	if body != "mock-http-response" {
		t.Errorf("Expected body 'mock-http-response', got '%s'", body)
	}
}
