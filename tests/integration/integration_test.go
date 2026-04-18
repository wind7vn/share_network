package integration

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wind/share_network/internal/client"
	"github.com/wind/share_network/internal/crypto"
	"github.com/wind/share_network/internal/server"
)

// MockExecutor implements client.Executor for testing
type MockExecutor struct{}

func (m *MockExecutor) Execute(command string, args []string) (string, string, int) {
	if command == "echo" {
		return strings.Join(args, " "), "", 0
	}
	return "", "command not found", 127
}

func TestFullE2EFlow(t *testing.T) {
	// 1. Generate RSA Keys in memory
	dir := t.TempDir()
	privFile := filepath.Join(dir, "server_test_priv.pem")
	pubFile := filepath.Join(dir, "server_test_pub.pem")
	cPrivFile := filepath.Join(dir, "client_test_priv.pem")
	cPubFile := filepath.Join(dir, "client_test_pub.pem")

	crypto.GenerateRSAKeyPair(privFile, pubFile)
	crypto.GenerateRSAKeyPair(cPrivFile, cPubFile)

	serverPrivBytes, _ := os.ReadFile(privFile)
	serverPriv, _ := crypto.ParseRSAPrivateKey(serverPrivBytes)

	clientPubBytes, _ := os.ReadFile(cPubFile)
	clientPub, _ := crypto.ParseRSAPublicKey(clientPubBytes)

	clientPrivBytes, _ := os.ReadFile(cPrivFile)
	clientPriv, _ := crypto.ParseRSAPrivateKey(clientPrivBytes)

	serverPubBytes, _ := os.ReadFile(pubFile)
	serverPub, _ := crypto.ParseRSAPublicKey(serverPubBytes)

	// 2. Setup Server Database (In-Memory/File)
	db, err := server.InitDB(filepath.Join(dir, "test_integration.db"))
	if err != nil {
		t.Fatalf("Failed to init in-memory DB: %v", err)
	}
	defer db.Close()

	// 3. Setup Server Hub
	hub := server.NewHub(db, serverPriv, clientPub)
	go hub.Run()

	// 4. Start HTTP Test Server
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		server.ServeWs(hub, w, r)
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// 5. Setup Client Agent
	// Convert http:// to ws://
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http")

	agent := client.NewAgent(
		"test-client-1",
		wsURL,
		&MockExecutor{},
		client.NewHTTPExecutor(),
		clientPriv,
		serverPub,
	)

	// Start agent in background
	go agent.Start()

	// 6. Wait for Handshake & Connection
	time.Sleep(2 * time.Second)

	// Verify DB state
	rows, err := db.Query(`SELECT client_id, status FROM agents WHERE client_id='test-client-1'`)
	if err != nil {
		t.Fatalf("Failed to query agents: %v", err)
	}
	defer rows.Close()

	found := false
	for rows.Next() {
		var id, status string
		rows.Scan(&id, &status)
		if id == "test-client-1" && status == "online" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Client did not register successfully or is not online")
	}

	// 7. Note: To test RCE from Server to Client, we would normally use the REST API
	// or hub.SendCommand directly if we expose it for testing.
	// We'll trust the Handshake succeeded if IsOnline is true,
	// because client only finishes Start() and readPump() after handshake.
}
