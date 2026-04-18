# AI Skills & Playbook

For AI Agents (like Cursor, Gemini, Copilot) participating in maintaining and developing this project:

## Skill 1: Build Process (CRITICAL)
This project has 2 distinct build methods. When asked to "Package / Build", you MUST identify which method the User intends:
- **Standard Build (`make package`)**: Automatically builds into `./dist/server` and `./dist/client` using the `.env` file configuration. Suitable for Development.
- **Embedded Zero-Config Build (`make build-embedded`)**:
  - Uses `ldflags` to inject the IP, Port, and all 4 RSA `.pem` security keys directly into the binary source (`.exe` / ELF).
  - Leaves zero footprint (immediately deletes `tmpkeys`), DOES NOT USE `//go:embed` to prevent leaking `.pem` files to Git.
  - Syntax: `SERVER_ADDR="wss://api.domain.com" SERVER_PORT="8080" make build-embedded`.
  - Prioritize this method when the User wants to "deploy to production" or "hide .env".

## Skill 2: Protocol Expansion (Adding features)
When the User requests a new feature (e.g., Screenshot, File Download):
1. **Never break crypto**: DO NOT modify `internal/crypto`.
2. Create a new struct in `internal/protocol/message.go` (e.g., `ScreenshotRequest`, `ScreenshotResponse`).
3. Declare constant types (e.g., `TypeScreenshotRequest = "screenshot_req"`).
4. Modify the handler in `internal/client/agent.go` and `internal/server/client.go` to catch the new type.

## Skill 3: Debugging
- `go-sqlite3` has been completely eliminated because it requires CGO (blocking Mac -> Windows cross-compilation). The system uses `modernc.org/sqlite`. DO NOT revert to `mattn/go-sqlite3`.
- If the Client drops connection constantly, it's highly likely a mismatched RSA Key pair. Ensure the Server holds the Client-Public key, and the Client holds the Server-Public key. The `build-embedded` script automatically handles this cross-key logic perfectly.
