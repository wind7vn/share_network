package server

import (
	"crypto/rsa"
	"path/filepath"
	"testing"
	"time"

	"github.com/wind/share_network/internal/crypto"
)

func TestHubRegistration(t *testing.T) {
	// Init DB
	db, _ := InitDB(filepath.Join(t.TempDir(), "test_hub.db"))
	defer db.Close()

	// Keys
	var serverPriv *rsa.PrivateKey
	var clientPub *rsa.PublicKey

	crypto.GenerateRSAKeyPair("tmp_priv.pem", "tmp_pub.pem")
	b1, _ := crypto.ParseRSAPrivateKey([]byte{})
	b2, _ := crypto.ParseRSAPublicKey([]byte{})
	serverPriv = b1
	clientPub = b2

	hub := NewHub(db, serverPriv, clientPub)
	go hub.Run()

	client := &Client{
		hub:  hub,
		ID:   "client-hub-test",
		send: make(chan []byte),
	}

	// Register
	hub.register <- client
	time.Sleep(100 * time.Millisecond)

	hub.mu.RLock()
	if _, ok := hub.clients[client.ID]; !ok {
		t.Errorf("Client was not registered in map")
	}
	hub.mu.RUnlock()

	clientData, err := hub.GetClient("client-hub-test")
	if err != nil || clientData == nil {
		t.Errorf("GetClient failed")
	}

	// Unregister
	hub.unregister <- client
	time.Sleep(100 * time.Millisecond)

	hub.mu.RLock()
	if _, ok := hub.clients[client.ID]; ok {
		t.Errorf("Client was not unregistered from map")
	}
	hub.mu.RUnlock()
}
