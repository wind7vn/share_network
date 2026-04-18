# Architecture & Protocol

## 1. Network Protocol (WebSocket + REST)
- The internal Admin network communicates with the Server via REST API (JSON).
- The Server communicates with Clients via WebSocket. Every message is packed inside the `protocol.Message` struct.

## 2. Encryption Mechanism (Hybrid RSA-AES Session Key)
The system DOES NOT trust WSS natively. Even over plain HTTP, the data is 100% secured:
- **Initialization**: Server generates a Key pair (Private/Public), Client generates a Key pair (Private/Public). Client keeps the Server's Public Key and its own Private Key.
- **Mutual Handshake (Anti-Fake Client)**:
  1. Upon connection, the Client randomly generates a `ClientNonce` (32 bytes), encrypts it with `ServerPubKey`, and sends it to the Server.
  2. The Server receives it, decrypts it with `ServerPrivKey` (Costs CPU only once). The Server generates a `ServerNonce`, encrypts it with `ClientPubKey`, and sends it back.
  3. Only a REAL Client possesses the `ClientPrivKey` to decrypt and retrieve the `ServerNonce`.
  4. Both sides hash `SHA256(ClientNonce + ServerNonce)` to compute a shared `SessionKey`.
- **Message Transmission Flow**:
  All subsequent commands/results use only `EncryptAES` (hardware-accelerated AES-GCM) with the `SessionKey`. There is no longer any CPU penalty for RSA decryption per message. The system achieves real-time speed equivalent to TLS 1.3.

## 3. Source Code Architecture (Standard Go Layout)
- `cmd/server`, `cmd/client`: Application entry points. Extracts Ldflags environments here.
- `internal/crypto`: The hybrid encryption engine.
- `internal/protocol`: Defines constant message types and structures (Command, Proxy).
- `internal/server`: WebSocket Hub, REST Handlers, SQLite Driver.
- `internal/client`: Shell Executor, HTTP Executor (infinite loops listening for commands).
- `scripts/`: Bash scripts for aggressive key embedding (Zero-Config Build).
