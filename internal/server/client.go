package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/wind/share_network/internal/crypto"
	"github.com/wind/share_network/internal/protocol"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 30 * time.Second
	pingPeriod = 20 * time.Second
)

type Client struct {
	hub *Hub
	ID  string
	conn *websocket.Conn
	send chan []byte

	pendingRequests   map[string]chan interface{}
	pendingRequestsMu sync.RWMutex

	sessionKey []byte
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	
	// 1. Wait for HandshakeClient
	_, messageBytes, err := c.conn.ReadMessage()
	if err != nil {
		log.Printf("Error reading handshake: %v", err)
		return
	}
	var msg protocol.Message
	if err := json.Unmarshal(messageBytes, &msg); err != nil {
		return
	}
	if msg.Type != protocol.TypeHandshakeClient {
		log.Printf("Expected handshake_client, got: %s", msg.Type)
		return
	}
	
	payloadBytes, _ := json.Marshal(msg.Payload)
	var hsClient protocol.HandshakePayload
	json.Unmarshal(payloadBytes, &hsClient)
	
	clientNonceEnc, err := base64.StdEncoding.DecodeString(hsClient.EncryptedNonce)
	if err != nil {
		return
	}
	clientNonce, err := crypto.DecryptRSA(clientNonceEnc, c.hub.privKey)
	if err != nil {
		log.Printf("Error decrypting client nonce: %v", err)
		return
	}

	// 2. Generate ServerNonce
	serverNonce := make([]byte, 32)
	io.ReadFull(rand.Reader, serverNonce)
	serverNonceEnc, err := crypto.EncryptRSA(serverNonce, c.hub.clientPubKey)
	if err != nil {
		return
	}
	
	// 3. Send HandshakeServer
	hsServerMsg := protocol.Message{
		Type: protocol.TypeHandshakeServer,
		Payload: protocol.HandshakePayload{
			EncryptedNonce: base64.StdEncoding.EncodeToString(serverNonceEnc),
		},
	}
	hsServerMsgBytes, _ := json.Marshal(hsServerMsg)
	if err := c.conn.WriteMessage(websocket.TextMessage, hsServerMsgBytes); err != nil {
		return
	}
	
	// 4. Compute SessionKey
	hash := sha256.New()
	hash.Write(clientNonce)
	hash.Write(serverNonce)
	c.sessionKey = hash.Sum(nil)
	
	log.Printf("Client %s completed secure handshake!", c.ID)

	for {
		_, messageBytes, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		var secureMsg protocol.Message
		if err := json.Unmarshal(messageBytes, &secureMsg); err != nil {
			log.Printf("Error unmarshalling message: %v", err)
			continue
		}

		if secureMsg.Type == protocol.TypeSecureMessage {
			payloadBytes, _ := json.Marshal(secureMsg.Payload)
			var secMsg protocol.SecureMessage
			if err := json.Unmarshal(payloadBytes, &secMsg); err != nil {
				log.Printf("Error unmarshalling secure payload: %v", err)
				continue
			}

			// Decrypt
			plaintext, err := crypto.DecryptAES(secMsg.Ciphertext, secMsg.Nonce, c.sessionKey)
			if err != nil {
				log.Printf("Error decrypting message from %s: %v", c.ID, err)
				continue
			}

			// Re-parse the inner plain message
			if err := json.Unmarshal(plaintext, &msg); err != nil {
				log.Printf("Error unmarshalling decrypted message: %v", err)
				continue
			}
		}

		switch msg.Type {
		case protocol.TypeCommandResponse, protocol.TypeErrorResponse:
			payloadBytes, _ := json.Marshal(msg.Payload)
			var resp protocol.CommandResponse
			if err := json.Unmarshal(payloadBytes, &resp); err != nil {
				log.Printf("Error unmarshalling payload to response: %v", err)
				continue
			}

			c.pendingRequestsMu.RLock()
			ch, exists := c.pendingRequests[resp.RequestID]
			c.pendingRequestsMu.RUnlock()

			if exists {
				ch <- &resp
				c.pendingRequestsMu.Lock()
				delete(c.pendingRequests, resp.RequestID)
				c.pendingRequestsMu.Unlock()
			} else {
				log.Printf("Received response for unknown request ID: %s", resp.RequestID)
			}
			
		case protocol.TypeHTTPResponse:
			payloadBytes, _ := json.Marshal(msg.Payload)
			var resp protocol.HTTPResponse
			if err := json.Unmarshal(payloadBytes, &resp); err != nil {
				log.Printf("Error unmarshalling payload to http response: %v", err)
				continue
			}

			c.pendingRequestsMu.RLock()
			ch, exists := c.pendingRequests[resp.RequestID]
			c.pendingRequestsMu.RUnlock()

			if exists {
				ch <- &resp
				c.pendingRequestsMu.Lock()
				delete(c.pendingRequests, resp.RequestID)
				c.pendingRequestsMu.Unlock()
			} else {
				log.Printf("Received response for unknown request ID: %s", resp.RequestID)
			}
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) sendSecure(innerMsg protocol.Message) error {
	if c.sessionKey == nil {
		return errors.New("client handshake not completed")
	}

	msgBytes, err := json.Marshal(innerMsg)
	if err != nil {
		return err
	}

	ciphertextStr, nonceStr, err := crypto.EncryptAES(msgBytes, c.sessionKey)
	if err != nil {
		return fmt.Errorf("failed to encrypt request: %v", err)
	}

	secMsg := protocol.Message{
		Type: protocol.TypeSecureMessage,
		Payload: protocol.SecureMessage{
			Ciphertext: ciphertextStr,
			Nonce:      nonceStr,
		},
	}
	encMsgBytes, _ := json.Marshal(secMsg)
	c.send <- encMsgBytes
	return nil
}

func (c *Client) SendCommand(req *protocol.CommandRequest) (*protocol.CommandResponse, error) {
	msg := protocol.Message{
		Type:    protocol.TypeCommandRequest,
		Payload: req,
	}

	respCh := make(chan interface{}, 1)

	c.pendingRequestsMu.Lock()
	c.pendingRequests[req.RequestID] = respCh
	c.pendingRequestsMu.Unlock()

	defer func() {
		c.pendingRequestsMu.Lock()
		delete(c.pendingRequests, req.RequestID)
		c.pendingRequestsMu.Unlock()
	}()

	if err := c.sendSecure(msg); err != nil {
		return nil, err
	}

	select {
	case resp := <-respCh:
		return resp.(*protocol.CommandResponse), nil
	case <-time.After(30 * time.Second):
		return nil, errors.New("timeout waiting for client response")
	}
}

func (c *Client) SendHTTPRequest(req *protocol.HTTPRequest) (*protocol.HTTPResponse, error) {
	msg := protocol.Message{
		Type:    protocol.TypeHTTPRequest,
		Payload: req,
	}

	respCh := make(chan interface{}, 1)

	c.pendingRequestsMu.Lock()
	c.pendingRequests[req.RequestID] = respCh
	c.pendingRequestsMu.Unlock()

	defer func() {
		c.pendingRequestsMu.Lock()
		delete(c.pendingRequests, req.RequestID)
		c.pendingRequestsMu.Unlock()
	}()

	if err := c.sendSecure(msg); err != nil {
		return nil, err
	}

	select {
	case resp := <-respCh:
		return resp.(*protocol.HTTPResponse), nil
	case <-time.After(30 * time.Second):
		return nil, errors.New("timeout waiting for client HTTP response")
	}
}
