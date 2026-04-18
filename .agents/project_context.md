# Project Context: Secure Remote Agent Network

## 1. Project Objective
Build a Client-Server Remote Command Execution (RCE) and Network Forwarding (HTTP Proxy) system in Golang. The system utilizes WebSocket as a real-time bi-directional communication channel, ensuring absolute security through a Hybrid Encryption mechanism (RSA + AES).

## 2. Core Components
- **Server (C&C Server)**: Acts as the command hub, managing hundreds or thousands of connected agents (Clients). It exposes RESTful APIs (`/api/execute`, `/api/proxy`) for Administrators to issue commands to any Client.
- **Client (Agent)**: Runs stealthily/persistently on the target or workstation machine. Receives commands from the Server, executes them locally (via `bash/cmd` or HTTP Requests), and securely returns the encrypted results.

## 3. State Management
- Uses the ultra-lightweight `modernc.org/sqlite` database (Pure Go, completely CGO-free).
- Every Client periodically sends a `Ping` every 20 seconds. The Server runs a background Cron job every 15 minutes to sweep and mark disconnected Agents as `offline`.
- Clients implement "Exponential Backoff" to automatically and persistently reconnect if the Server crashes or network drops.
