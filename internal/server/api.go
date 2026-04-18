package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/wind/share_network/internal/protocol"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for simplicity, tighten in prod
	},
}

// ServeWs handles websocket requests from the peer.
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// Require client ID in query string
	clientID := r.URL.Query().Get("client_id")
	if clientID == "" {
		http.Error(w, "client_id is required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Upgrade error: %v\n", err)
		return
	}

	client := &Client{
		hub:             hub,
		ID:              clientID,
		conn:            conn,
		send:            make(chan []byte, 256),
		pendingRequests: make(map[string]chan interface{}),
	}
	client.hub.register <- client

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	go client.writePump()
	go client.readPump()
}

// ExecuteCommandRequest is the JSON body for the POST /api/execute endpoint
type ExecuteCommandRequest struct {
	ClientID string   `json:"client_id"`
	Command  string   `json:"command"`
	Args     []string `json:"args,omitempty"`
}

// HandleExecuteCommand handles the REST API call to send a command to a client
func HandleExecuteCommand(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req ExecuteCommandRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		client, err := hub.GetClient(req.ClientID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		cmdReq := &protocol.CommandRequest{
			RequestID: uuid.New().String(),
			Command:   req.Command,
			Args:      req.Args,
		}

		resp, err := client.SendCommand(cmdReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusGatewayTimeout)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

// HandleProxyRequest handles the REST API call to proxy an HTTP request through a client
func HandleProxyRequest(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req protocol.HTTPRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		clientID := r.URL.Query().Get("client_id")
		if clientID == "" {
			http.Error(w, "client_id query parameter is required", http.StatusBadRequest)
			return
		}

		client, err := hub.GetClient(clientID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		req.RequestID = uuid.New().String()

		resp, err := client.SendHTTPRequest(&req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusGatewayTimeout)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
