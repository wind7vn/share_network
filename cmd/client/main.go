package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"crypto/rsa"
	"encoding/base64"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/wind/share_network/internal/client"
	"github.com/wind/share_network/internal/crypto"
)

// Injected via ldflags
var (
	ClientPrivBase64   string
	ServerPubBase64    string
	EmbeddedServerAddr string
)

func main() {
	_ = godotenv.Load()

	defaultServerAddr := os.Getenv("SERVER_ADDR")
	if EmbeddedServerAddr != "" {
		defaultServerAddr = EmbeddedServerAddr
	} else if defaultServerAddr == "" {
		defaultServerAddr = "localhost:8080"
	}
	serverAddr := flag.String("server", defaultServerAddr, "Server address")

	defaultID := os.Getenv("CLIENT_ID")
	if defaultID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			hostname = "unknown-host"
		}
		defaultID = fmt.Sprintf("%s-%s", hostname, uuid.New().String()[:8])
	}
	clientID := flag.String("id", defaultID, "Client ID")
	defaultPubKeyFile := os.Getenv("SERVER_PUB_KEY")
	if defaultPubKeyFile == "" {
		defaultPubKeyFile = "./server_public.pem"
	}
	serverPubKeyFile := flag.String("server_pubkey", defaultPubKeyFile, "Path to the Server's RSA public key file")

	defaultPrivKeyFile := os.Getenv("CLIENT_PRIV_KEY")
	if defaultPrivKeyFile == "" {
		defaultPrivKeyFile = "./client_private.pem"
	}
	clientPrivKeyFile := flag.String("client_privkey", defaultPrivKeyFile, "Path to the Client's RSA private key file")

	flag.Parse()

	var serverPubKey *rsa.PublicKey
	var clientPrivKey *rsa.PrivateKey
	var err error

	if ClientPrivBase64 != "" && ServerPubBase64 != "" {
		log.Println("Using embedded keys from ldflags...")

		privBytes, err := base64.StdEncoding.DecodeString(ClientPrivBase64)
		if err != nil {
			log.Fatalf("Failed to decode embedded ClientPrivBase64: %v", err)
		}
		clientPrivKey, err = crypto.ParseRSAPrivateKey(privBytes)
		if err != nil {
			log.Fatalf("Failed to parse embedded ClientPrivKey: %v", err)
		}

		pubBytes, err := base64.StdEncoding.DecodeString(ServerPubBase64)
		if err != nil {
			log.Fatalf("Failed to decode embedded ServerPubBase64: %v", err)
		}
		serverPubKey, err = crypto.ParseRSAPublicKey(pubBytes)
		if err != nil {
			log.Fatalf("Failed to parse embedded ServerPubKey: %v", err)
		}
	} else {
		serverPubKey, err = crypto.LoadRSAPublicKey(*serverPubKeyFile)
		if err != nil {
			log.Fatalf("Failed to load server public key file: %v", err)
		}
		
		clientPrivKey, err = crypto.LoadRSAPrivateKey(*clientPrivKeyFile)
		if err != nil {
			log.Fatalf("Failed to load client private key file: %v", err)
		}
	}

	log.Printf("Starting agent %s connecting to %s", *clientID, *serverAddr)

	executor := client.NewShellExecutor()
	httpExecutor := client.NewHTTPExecutor()
	agent := client.NewAgent(*clientID, *serverAddr, executor, httpExecutor, clientPrivKey, serverPubKey)

	go agent.Start()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down agent...")
}
