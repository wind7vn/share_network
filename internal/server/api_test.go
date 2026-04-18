package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"github.com/wind/share_network/internal/protocol"
)

func TestHandleExecuteCommand_MissingClient(t *testing.T) {
	db, _ := InitDB(filepath.Join(t.TempDir(), "test_api_1.db"))
	defer db.Close()
	hub := NewHub(db, nil, nil)

	reqBody := `{"client_id": "non-existent", "command": "ls"}`
	req := httptest.NewRequest(http.MethodPost, "/api/execute", bytes.NewBufferString(reqBody))
	w := httptest.NewRecorder()

	handler := HandleExecuteCommand(hub)
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected 404, got %d", w.Code)
	}
}

func TestHandleProxyRequest_InvalidBody(t *testing.T) {
	db, _ := InitDB(filepath.Join(t.TempDir(), "test_api_2.db"))
	defer db.Close()
	hub := NewHub(db, nil, nil)

	reqBody := `{"invalid_json": `
	req := httptest.NewRequest(http.MethodPost, "/api/proxy", bytes.NewBufferString(reqBody))
	w := httptest.NewRecorder()

	handler := HandleProxyRequest(hub)
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for invalid JSON, got %d", w.Code)
	}
}

func TestHandleExecuteCommand_ValidRequest(t *testing.T) {
	// Need to mock client to accept channel input
	db, _ := InitDB(filepath.Join(t.TempDir(), "test_api_3.db"))
	defer db.Close()
	hub := NewHub(db, nil, nil)
	
	client := &Client{
		ID:              "test-bot",
		hub:             hub,
		pendingRequests: make(map[string]chan interface{}),
		sessionKey:      []byte("12345678901234567890123456789012"), // 32 bytes mock key
		send:            make(chan []byte, 10),
	}
	hub.clients["test-bot"] = client

	// Mock async response
	go func() {
		// wait for request to be registered
		for len(client.pendingRequests) == 0 {
			// give it some time
		}
		for reqID, ch := range client.pendingRequests {
			ch <- &protocol.CommandResponse{RequestID: reqID, Output: "mock-output"}
			delete(client.pendingRequests, reqID)
			break
		}
	}()

	reqBody := `{"client_id": "test-bot", "command": "ls"}`
	req := httptest.NewRequest(http.MethodPost, "/api/execute", bytes.NewBufferString(reqBody))
	w := httptest.NewRecorder()

	handler := HandleExecuteCommand(hub)
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["output"] != "mock-output" {
		t.Errorf("Expected mock-output, got %v", resp["output"])
	}
}
