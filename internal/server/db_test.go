package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDBOperations(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "test_agents.db")

	db, err := InitDB(dbFile)
	if err != nil {
		t.Fatalf("Failed to init DB: %v", err)
	}
	defer db.Close()

	// Test UpdateAgentStatus (Online)
	db.UpdateAgentStatus("agent-1", "online", "127.0.0.1")

	// GetAgents by direct query
	rows, err := db.Query("SELECT client_id, status FROM agents WHERE client_id='agent-1'")
	if err != nil {
		t.Fatalf("Failed to query DB: %v", err)
	}
	defer rows.Close()

	if !rows.Next() {
		t.Fatalf("Agent not inserted")
	}

	var id, status string
	rows.Scan(&id, &status)
	if id != "agent-1" || status != "online" {
		t.Errorf("Agent status mismatch")
	}

	// Test UpdateAgentStatus (Offline)
	db.UpdateAgentStatus("agent-1", "offline", "127.0.0.1")

	// Test MarkAllOffline
	db.UpdateAgentStatus("agent-2", "online", "127.0.0.1")
	db.MarkAllOffline()

	rows2, _ := db.Query("SELECT status FROM agents WHERE client_id='agent-2'")
	defer rows2.Close()
	if rows2.Next() {
		var s string
		rows2.Scan(&s)
		if s != "offline" {
			t.Errorf("Agent 2 should be offline after MarkAllOffline, got %s", s)
		}
	}

	// Test LogActiveAgents (just ensuring it doesn't panic)
	db.UpdateAgentStatus("agent-3", "online", "127.0.0.1")
	db.LogActiveAgents()
}
