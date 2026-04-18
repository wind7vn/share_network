package protocol

import (
	"encoding/json"
	"testing"
)

func TestMessageSerialization(t *testing.T) {
	req := CommandRequest{
		RequestID: "req-123",
		Command:   "ls",
		Args:      []string{"-la"},
	}

	msg := Message{
		Type:    TypeCommandRequest,
		Payload: req,
	}

	// Marshal
	bytes, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal message: %v", err)
	}

	// Unmarshal
	var decodedMsg Message
	if err := json.Unmarshal(bytes, &decodedMsg); err != nil {
		t.Fatalf("Failed to unmarshal message: %v", err)
	}

	if decodedMsg.Type != TypeCommandRequest {
		t.Errorf("Expected type %s, got %s", TypeCommandRequest, decodedMsg.Type)
	}

	// Extract payload
	payloadBytes, _ := json.Marshal(decodedMsg.Payload)
	var decodedReq CommandRequest
	json.Unmarshal(payloadBytes, &decodedReq)

	if decodedReq.RequestID != req.RequestID || decodedReq.Command != req.Command {
		t.Errorf("Payload mismatch after decoding")
	}
}

func TestHandshakePayload(t *testing.T) {
	hs := HandshakePayload{
		EncryptedNonce: "base64-encoded-nonce",
	}

	msg := Message{
		Type:    TypeHandshakeClient,
		Payload: hs,
	}

	bytes, _ := json.Marshal(msg)
	var decodedMsg Message
	json.Unmarshal(bytes, &decodedMsg)

	payloadBytes, _ := json.Marshal(decodedMsg.Payload)
	var decodedHs HandshakePayload
	json.Unmarshal(payloadBytes, &decodedHs)

	if decodedHs.EncryptedNonce != hs.EncryptedNonce {
		t.Errorf("Handshake payload mismatch")
	}
}
