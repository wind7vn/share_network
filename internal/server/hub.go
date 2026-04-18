package server

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"sync"
)

// Hub maintains the set of active clients and handles communication routing.
type Hub struct {
	// Registered clients map: ClientID -> Client
	clients map[string]*Client

	// Inbound connection requests from the clients.
	register chan *Client

	// Inbound disconnection requests from clients.
	unregister chan *Client

	db           *DB
	privKey      *rsa.PrivateKey
	clientPubKey *rsa.PublicKey
	mu           sync.RWMutex
}

func NewHub(db *DB, privKey *rsa.PrivateKey, clientPubKey *rsa.PublicKey) *Hub {
	return &Hub{
		register:     make(chan *Client),
		unregister:   make(chan *Client),
		clients:      make(map[string]*Client),
		db:           db,
		privKey:      privKey,
		clientPubKey: clientPubKey,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			// Override if client ID already exists
			if oldClient, ok := h.clients[client.ID]; ok {
				close(oldClient.send)
			}
			h.clients[client.ID] = client
			h.mu.Unlock()
			ip := "unknown"
			if client.conn != nil {
				ip = client.conn.RemoteAddr().String()
			}
			h.db.UpdateAgentStatus(client.ID, "online", ip)
			fmt.Printf("Client %s connected\n", client.ID)
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
				close(client.send)
			}
			h.mu.Unlock()
			ip := "unknown"
			if client.conn != nil {
				ip = client.conn.RemoteAddr().String()
			}
			h.db.UpdateAgentStatus(client.ID, "offline", ip)
			fmt.Printf("Client %s disconnected\n", client.ID)
		}
	}
}

func (h *Hub) GetClient(id string) (*Client, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	client, ok := h.clients[id]
	if !ok {
		return nil, errors.New("client not connected")
	}
	return client, nil
}
