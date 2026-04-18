# Secure Remote Agent Network 🚀

A wide-area network administration system (Remote Command Execution & HTTP Reverse Proxy) written entirely in Golang. Designed with a **1 Server - N Clients** architecture, focusing on absolute security and the ability to handle tens of thousands of concurrent connections.

## ✨ Key Features

- **End-to-End Encryption (E2EE)**: Custom Hybrid Crypto mechanism. Uses **RSA-2048** for Mutual Handshake upon initialization and **AES-GCM** with a One-Time Session Key for the data stream. Achieves real-time speeds comparable to TLS 1.3 without relying on external SSL infrastructure.
- **Mutual Authentication**: Prevents *Fake Client* or *Fake Server* attacks. Only a Client holding the correct Private Key can generate a SessionKey to communicate.
- **Zero-Configuration Deployment (LDFlags)**: Supports hardcoding the IP, Port, and all RSA keys directly into the binary file (`.exe`, ELF) during compilation. You only need to deliver a single executable file to the target/client without worrying about config leaks or key exposure.
- **No-CGO & Cross-Platform**: Uses `modernc.org/sqlite` instead of `mattn/go-sqlite3`, allowing cross-compilation for Windows, Linux, and Mac natively without setting up complex C/C++ toolchains.
- **Database Optimization**: Database writes are heavily optimized. Heartbeat signals (Ping/Pong) are maintained in RAM (Goroutines & Channels) and only interact with SQLite upon Connect/Disconnect events.

---

## 🌊 Application Flow (Sequence Diagram)

Below is the execution flow, representing how the components interact securely without needing a diagram renderer.

```text
### Phase 1: Secure Mutual Handshake (RSA Security)
This phase establishes the shared secret without exposing it to the network.

[ Client ] ────────────── [WS Connect] ──────────────▶ [ Server ]
[ Client ] ── ClientNonce (Encrypted w/ ServerPubKey) ─▶ [ Server ]
                                                       *(Server decrypts with ServerPrivKey)*
                                                       *(Server generates ServerNonce)*
[ Client ] ◀─ ServerNonce (Encrypted w/ ClientPubKey) ── [ Server ]
*(Client decrypts with ClientPrivKey)*

👉 Both sides derive memory-only SessionKey = SHA256(ClientNonce + ServerNonce)


### Phase 2: High-speed Encrypted Channel (AES-GCM)
The network switches to hardware-accelerated AES-GCM.

[ Client ] ◀────────────── Ping (Keep-Alive) ─────────── [ Server ] (Every 20s)
[ Client ] ─────────────── Pong (Keep-Alive) ──────────▶ [ Server ]


### Phase 3: Remote Command Execution (RCE Flow)
How a remote command reaches the target and returns securely.

[ Admin ]  ── POST /api/execute {"command": "ls"} ──▶ [ Server ]
                                                      *(Encrypts JSON with AES SessionKey)*
[ Client ] ◀── TypeSecureMessage (WebSocket binary) ─── [ Server ]
*(Decrypts AES)*
*(Executes command on OS)*
*(Encrypts Output with AES)*
[ Client ] ─── TypeSecureMessage (WebSocket binary) ──▶ [ Server ]
                                                      *(Decrypts AES)*
[ Admin ]  ◀────── HTTP 200 {"output": "..."} ─────── [ Server ]
```

---

## 🛠 Build & Installation Guide

The system provides 2 packaging methods depending on your needs.

### Method 1: Embedded Build (Zero-Config) - RECOMMENDED
This is the ideal packaging method for release. This command automatically generates RSA key pairs (if missing), hardcodes the IP/Domain and security keys into the source code, and outputs an independent standalone software.

```bash
# Replace with your VPS IP/Domain and Port
SERVER_ADDR="wss://api.yourdomain.com" SERVER_PORT="8080" make build-embedded
```

**Result:** All executables will be in the `bin/` directory.
- Send the `client-embedded-windows-amd64.exe` file to the target machine.
- Deploy the `server-embedded-linux-amd64` file to your VPS.
- No `.env` or `.pem` files are needed to run them!

### Method 2: Standard Build (For Development)
If you want to develop and test in a Local environment, or manage `.env` and `.pem` files manually:

```bash
make package
```

The source code will be exported to the `dist/server` and `dist/client` directories. You must manually copy the `client_private.pem` and `server_public.pem` files to the Client folder.

---

## 📡 API Reference (For Admins)

The server exposes several local REST APIs for Admins or other services to issue commands to the Agent Network.

### 1. Remote Shell Execution
**Endpoint:** `POST /api/execute`

**Request Body:**
```json
{
  "client_id": "bot-xyz-123",
  "command": "ls",
  "args": ["-la", "/var/www"]
}
```

**Response (After Client execution):**
```json
{
  "request_id": "uuid-...",
  "output": "total 12\ndrwxr-xr-x...",
  "error": "",
  "exit_code": 0
}
```

### 2. HTTP Proxy Routing
Use the Client machine to perform HTTP requests (e.g., download files, bypass internal firewalls).
**Endpoint:** `POST /api/proxy`

**Request Body:**
```json
{
  "client_id": "bot-xyz-123",
  "method": "GET",
  "url": "https://api.ipify.org?format=json",
  "headers": {
    "Authorization": "Bearer Token..."
  }
}
```

---

## 🎨 Admin UI Mockup Concept

Since the "Core Backend" is fully built through REST APIs, you can freely build a Frontend (e.g., using ReactJS/VueJS) to consume these APIs. Below is a sketch of how the Admin interface would look:

> **Network Overview**: 🟢 12 Agents Online | 🔴 2 Agents Offline | ⚡ Bandwidth: 1.4 Mbps
> **Server Connection**: `wss://api.yourdomain.com` (E2EE Secured)

### 🖥️ Agent Fleet Table

| Status | Client ID | Interface IP | OS | Last Seen | Dashboard Actions |
| :---: | :--- | :--- | :--- | :--- | :--- |
| 🟢 | `desktop-win11-finance` | `192.168.1.10` | 🪟 Windows 11 | `Just now` | `[ 💻 Terminal ]` `[ 🌐 Proxy ]` |
| 🟢 | `ubuntu-vps-backend` | `10.0.0.54` | 🐧 Ubuntu 22.04 | `Just now` | `[ 💻 Terminal ]` `[ 🌐 Proxy ]` |
| 🔴 | `macbook-pro-marketing` | `192.168.1.22` | 🍎 macOS 14 | `2 hours ago` | `[ ⚠️ Flag Error ]` |
| 🟢 | `raspberry-pi-sensor` | `192.168.1.99` | 🐧 Debian 11 | `15 secs ago`| `[ 💻 Terminal ]` `[ 🌐 Proxy ]` |

### 💻 Remote Terminal Session

Targeting machine: **`ubuntu-vps-backend`** (ID: 0x8a9b...)

```bash
root@ubuntu-vps-backend:~$ uptime
 12:15:00 up 14 days,  3:12,  1 user,  load average: 0.05, 0.03, 0.01

root@ubuntu-vps-backend:~$ cat /etc/os-release | grep PRETTY_NAME
PRETTY_NAME="Ubuntu 22.04.2 LTS"

root@ubuntu-vps-backend:~$ ps aux | grep nginx
root      1024  0.0  0.1  14232  1024 ?        Ss   Mar01   0:00 nginx: master process
www-data  1025  0.0  0.2  14500  2048 ?        S    Mar01   0:15 nginx: worker process

root@ubuntu-vps-backend:~$ █
```

### 📊 Audit Logs
- `[12:15:10]` 📥 **System** received Handshake packet from Client `raspberry-pi-sensor`. `SessionKey` allocated.
- `[12:14:02]` 🌐 **Admin** called HTTP Proxy `GET https://ipinfo.io` through `desktop-win11-finance` ➜ `[✅ HTTP 200 OK]`
- `[12:12:45]` 💻 **Admin** executed command `uptime` on `ubuntu-vps-backend` ➜ `[✅ Success]`

---
**License**: Private / Proprietary.
