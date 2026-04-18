package client

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/wind/share_network/internal/crypto"
	"github.com/wind/share_network/internal/protocol"
)

type Agent struct {
	clientID     string
	serverAddr   string
	executor     Executor
	httpExecutor *HTTPExecutor
	conn         *websocket.Conn
	privKey      *rsa.PrivateKey
	serverPubKey *rsa.PublicKey
	sessionKey   []byte
}

func NewAgent(clientID string, serverAddr string, executor Executor, httpExecutor *HTTPExecutor, privKey *rsa.PrivateKey, serverPubKey *rsa.PublicKey) *Agent {
	return &Agent{
		clientID:     clientID,
		serverAddr:   serverAddr,
		executor:     executor,
		httpExecutor: httpExecutor,
		privKey:      privKey,
		serverPubKey: serverPubKey,
	}
}

func (a *Agent) Start() {
	var u url.URL
	parsed, err := url.Parse(a.serverAddr)
	if err == nil && parsed.Scheme != "" && parsed.Host != "" {
		u = *parsed
		u.Path = "/ws"
		u.RawQuery = "client_id=" + a.clientID
	} else {
		u = url.URL{Scheme: "ws", Host: a.serverAddr, Path: "/ws", RawQuery: "client_id=" + a.clientID}
	}

	retryInterval := 2 * time.Second
	maxRetryInterval := 30 * time.Second

	for {
		log.Printf("Connecting to %s", u.String())
		c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err != nil {
			log.Printf("Dial error: %v. Retrying in %v...", err, retryInterval)
			time.Sleep(retryInterval)
			if retryInterval < maxRetryInterval {
				retryInterval *= 2
			}
			continue
		}

		retryInterval = 2 * time.Second
		a.conn = c
		log.Println("Connected to server")

		if err := a.handshake(); err != nil {
			log.Printf("Handshake failed: %v", err)
			a.conn.Close()
			time.Sleep(retryInterval)
			continue
		}
		log.Println("Secure handshake complete!")

		err = a.readPump()
		log.Printf("Connection lost: %v. Reconnecting...", err)

		if a.conn != nil {
			a.conn.Close()
		}
		time.Sleep(retryInterval)
	}
}

func (a *Agent) handshake() error {
	// 1. Generate client nonce
	clientNonce := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, clientNonce); err != nil {
		return err
	}

	// 2. Encrypt with ServerPubKey
	encNonce, err := crypto.EncryptRSA(clientNonce, a.serverPubKey)
	if err != nil {
		return err
	}

	// 3. Send HandshakeClient
	msg := protocol.Message{
		Type: protocol.TypeHandshakeClient,
		Payload: protocol.HandshakePayload{
			EncryptedNonce: base64.StdEncoding.EncodeToString(encNonce),
		},
	}
	msgBytes, _ := json.Marshal(msg)
	if err := a.conn.WriteMessage(websocket.TextMessage, msgBytes); err != nil {
		return err
	}

	// 4. Wait for Server Handshake
	_, respBytes, err := a.conn.ReadMessage()
	if err != nil {
		return err
	}
	var resp protocol.Message
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return err
	}
	if resp.Type != protocol.TypeHandshakeServer {
		return fmt.Errorf("expected server handshake, got %s", resp.Type)
	}

	// 5. Decrypt Server Nonce
	payloadBytes, _ := json.Marshal(resp.Payload)
	var hsPayload protocol.HandshakePayload
	if err := json.Unmarshal(payloadBytes, &hsPayload); err != nil {
		return err
	}

	serverNonceEnc, err := base64.StdEncoding.DecodeString(hsPayload.EncryptedNonce)
	if err != nil {
		return err
	}

	serverNonce, err := crypto.DecryptRSA(serverNonceEnc, a.privKey)
	if err != nil {
		return err
	}

	// 6. Calculate Shared Secret (SessionKey)
	hash := sha256.New()
	hash.Write(clientNonce)
	hash.Write(serverNonce)
	a.sessionKey = hash.Sum(nil)

	return nil
}

func (a *Agent) readPump() error {
	for {
		_, messageBytes, err := a.conn.ReadMessage()
		if err != nil {
			return err
		}

		var msg protocol.Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			log.Printf("Error unmarshalling message: %v", err)
			continue
		}

		if msg.Type == protocol.TypeSecureMessage {
			payloadBytes, _ := json.Marshal(msg.Payload)
			var secMsg protocol.SecureMessage
			if err := json.Unmarshal(payloadBytes, &secMsg); err != nil {
				log.Printf("Error unmarshalling secure payload: %v", err)
				continue
			}

			// Decrypt AES
			plaintext, err := crypto.DecryptAES(secMsg.Ciphertext, secMsg.Nonce, a.sessionKey)
			if err != nil {
				log.Printf("Error decrypting secure message: %v", err)
				continue
			}

			// Re-parse the inner plain message
			if err := json.Unmarshal(plaintext, &msg); err != nil {
				log.Printf("Error unmarshalling decrypted message: %v", err)
				continue
			}
		}

		if msg.Type == protocol.TypeCommandRequest {
			payloadBytes, _ := json.Marshal(msg.Payload)
			var req protocol.CommandRequest
			if err := json.Unmarshal(payloadBytes, &req); err != nil {
				continue
			}
			go a.handleCommand(&req)
		}

		if msg.Type == protocol.TypeHTTPRequest {
			payloadBytes, _ := json.Marshal(msg.Payload)
			var req protocol.HTTPRequest
			if err := json.Unmarshal(payloadBytes, &req); err != nil {
				continue
			}
			go a.handleHTTPRequest(&req)
		}
	}
}

func (a *Agent) handleHTTPRequest(req *protocol.HTTPRequest) {
	log.Printf("Proxying HTTP request: %s %s", req.Method, req.URL)

	statusCode, headers, body, err := a.httpExecutor.Do(req.Method, req.URL, req.Headers, req.Body)
	
	var errStr string
	if err != nil {
		errStr = err.Error()
	}

	resp := &protocol.HTTPResponse{
		RequestID:  req.RequestID,
		StatusCode: statusCode,
		Headers:    headers,
		Body:       body,
		Error:      errStr,
	}

	msg := protocol.Message{
		Type:    protocol.TypeHTTPResponse,
		Payload: resp,
	}

	a.sendSecure(msg)
}

func (a *Agent) handleCommand(req *protocol.CommandRequest) {
	log.Printf("Executing command: %s %v", req.Command, req.Args)
	
	output, errOut, exitCode := a.executor.Execute(req.Command, req.Args)
	
	var fullErr string
	if exitCode != 0 || errOut != "" {
		fullErr = errOut
	}

	resp := &protocol.CommandResponse{
		RequestID: req.RequestID,
		Output:    output,
		Error:     fullErr,
		ExitCode:  exitCode,
	}

	msg := protocol.Message{
		Type:    protocol.TypeCommandResponse,
		Payload: resp,
	}

	a.sendSecure(msg)
}

func (a *Agent) sendSecure(msg protocol.Message) {
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshalling response: %v", err)
		return
	}

	ciphertextStr, nonceStr, err := crypto.EncryptAES(msgBytes, a.sessionKey)
	if err != nil {
		log.Printf("Error encrypting response: %v", err)
		return
	}

	secMsg := protocol.Message{
		Type: protocol.TypeSecureMessage,
		Payload: protocol.SecureMessage{
			Ciphertext: ciphertextStr,
			Nonce:      nonceStr,
		},
	}
	encMsgBytes, _ := json.Marshal(secMsg)
	a.conn.WriteMessage(websocket.TextMessage, encMsgBytes)
}
