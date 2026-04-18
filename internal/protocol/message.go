package protocol

// MessageType indicates the type of the message
type MessageType string

const (
	TypeCommandRequest  MessageType = "command_request"
	TypeCommandResponse MessageType = "command_response"
	TypeHTTPRequest     MessageType = "http_request"
	TypeHTTPResponse    MessageType = "http_response"
	TypeErrorResponse   MessageType = "error_response"
	TypeHandshakeClient MessageType = "handshake_client"
	TypeHandshakeServer MessageType = "handshake_server"
	TypeSecureMessage   MessageType = "secure_message"
)

// Message is the generic wrapper for all WebSocket communications
type Message struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}

// CommandRequest represents a request to execute a shell command on the client
type CommandRequest struct {
	RequestID string `json:"request_id"`
	Command   string `json:"command"`
	Args      []string `json:"args,omitempty"`
}

// CommandResponse represents the result of the command execution from the client
type CommandResponse struct {
	RequestID string `json:"request_id"`
	Output    string `json:"output"`
	Error     string `json:"error,omitempty"`
	ExitCode  int    `json:"exit_code"`
}

// SecureMessage wraps an AES-encrypted payload
type SecureMessage struct {
	Ciphertext string `json:"ciphertext"` // base64
	Nonce      string `json:"nonce"`      // base64
}

type HandshakePayload struct {
	EncryptedNonce string `json:"encrypted_nonce"` // base64 RSA encrypted
}

// HTTPRequest represents a network request to be made by the client
type HTTPRequest struct {
	RequestID string            `json:"request_id"`
	Method    string            `json:"method"` // GET, POST, PUT, DELETE, etc.
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      string            `json:"body,omitempty"`
}

// HTTPResponse represents the network response returned by the client
type HTTPResponse struct {
	RequestID  string            `json:"request_id"`
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       string            `json:"body"`
	Error      string            `json:"error,omitempty"`
}
