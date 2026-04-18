#!/bin/bash
set -e

SERVER_ADDR=${SERVER_ADDR:-"localhost:8080"}
SERVER_PORT=${SERVER_PORT:-"8080"}

echo "Generating or loading embedded keys..."
mkdir -p keys
go run scripts/genkeys.go

echo "Building embedded binaries (SERVER_ADDR=$SERVER_ADDR, SERVER_PORT=$SERVER_PORT)..."
SERVER_PRIV=$(cat keys/server_private.pem | base64 | tr -d '\n' | tr -d '\r')
CLIENT_PUB=$(cat keys/client_public.pem | base64 | tr -d '\n' | tr -d '\r')
CLIENT_PRIV=$(cat keys/client_private.pem | base64 | tr -d '\n' | tr -d '\r')
SERVER_PUB=$(cat keys/server_public.pem | base64 | tr -d '\n' | tr -d '\r')

GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-X main.ServerPrivBase64=$SERVER_PRIV -X main.ClientPubBase64=$CLIENT_PUB -X main.EmbeddedServerPort=$SERVER_PORT" -o bin/server-embedded-linux-amd64 cmd/server/main.go
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-X main.ClientPrivBase64=$CLIENT_PRIV -X main.ServerPubBase64=$SERVER_PUB -X main.EmbeddedServerAddr=$SERVER_ADDR" -o bin/client-embedded-linux-amd64 cmd/client/main.go
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-X main.ClientPrivBase64=$CLIENT_PRIV -X main.ServerPubBase64=$SERVER_PUB -X main.EmbeddedServerAddr=$SERVER_ADDR" -o bin/client-embedded-windows-amd64.exe cmd/client/main.go

echo "Embedded binaries generated in bin/ (Keys reused from keys/ directory!)"
