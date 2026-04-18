package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"crypto/rsa"
	"encoding/base64"

	"github.com/joho/godotenv"
	"github.com/wind/share_network/internal/crypto"
	"github.com/wind/share_network/internal/server"
)

// Injected via ldflags
var (
	ServerPrivBase64   string
	ClientPubBase64    string
	EmbeddedServerPort string
)

func main() {
	_ = godotenv.Load() // Ignore error if .env not found

	port := os.Getenv("SERVER_PORT")
	if EmbeddedServerPort != "" {
		port = EmbeddedServerPort
	} else if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data.db"
	}

	db, err := server.InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to init DB: %v", err)
	}
	defer db.Close()
	
	// Clear ghost states (leftover online statuses from previous crashes)
	db.MarkAllOffline()

	serverPrivKeyFile := os.Getenv("SERVER_PRIV_KEY")
	if serverPrivKeyFile == "" {
		serverPrivKeyFile = "./server_private.pem"
	}
	serverPubKeyFile := os.Getenv("SERVER_PUB_KEY")
	if serverPubKeyFile == "" {
		serverPubKeyFile = "./server_public.pem"
	}
	clientPrivKeyFile := os.Getenv("CLIENT_PRIV_KEY")
	if clientPrivKeyFile == "" {
		clientPrivKeyFile = "./client_private.pem"
	}
	clientPubKeyFile := os.Getenv("CLIENT_PUB_KEY")
	if clientPubKeyFile == "" {
		clientPubKeyFile = "./client_public.pem"
	}
	
	var serverPrivKey *rsa.PrivateKey
	var clientPubKey *rsa.PublicKey

	// If keys are embedded via ldflags
	if ServerPrivBase64 != "" && ClientPubBase64 != "" {
		log.Println("Using embedded keys from ldflags...")
		
		privBytes, err := base64.StdEncoding.DecodeString(ServerPrivBase64)
		if err != nil {
			log.Fatalf("Failed to decode embedded ServerPrivBase64: %v", err)
		}
		serverPrivKey, err = crypto.ParseRSAPrivateKey(privBytes)
		if err != nil {
			log.Fatalf("Failed to parse embedded ServerPrivKey: %v", err)
		}

		pubBytes, err := base64.StdEncoding.DecodeString(ClientPubBase64)
		if err != nil {
			log.Fatalf("Failed to decode embedded ClientPubBase64: %v", err)
		}
		clientPubKey, err = crypto.ParseRSAPublicKey(pubBytes)
		if err != nil {
			log.Fatalf("Failed to parse embedded ClientPubKey: %v", err)
		}
	} else {
		// Load from files (Fallback)
		if _, err := os.Stat(serverPrivKeyFile); os.IsNotExist(err) {
			if err := crypto.GenerateRSAKeyPair(serverPrivKeyFile, serverPubKeyFile); err != nil {
				log.Fatalf("Failed to generate Server RSA key pair: %v", err)
			}
			log.Printf("Generated Server RSA keys: %s, %s", serverPrivKeyFile, serverPubKeyFile)
			
			if err := crypto.GenerateRSAKeyPair(clientPrivKeyFile, clientPubKeyFile); err != nil {
				log.Fatalf("Failed to generate Client RSA key pair: %v", err)
			}
			log.Printf("Generated Client RSA keys: %s, %s", clientPrivKeyFile, clientPubKeyFile)
		}

		serverPrivKey, err = crypto.LoadRSAPrivateKey(serverPrivKeyFile)
		if err != nil {
			log.Fatalf("Failed to load server private key file: %v", err)
		}
		
		clientPubKey, err = crypto.LoadRSAPublicKey(clientPubKeyFile)
		if err != nil {
			log.Fatalf("Failed to load client public key file: %v", err)
		}
	}

	hub := server.NewHub(db, serverPrivKey, clientPubKey)
	go hub.Run()

	// Background job to log active agents every 15 minutes
	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			db.LogActiveAgents()
		}
	}()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		server.ServeWs(hub, w, r)
	})

	http.HandleFunc("/api/execute", server.HandleExecuteCommand(hub))
	http.HandleFunc("/api/proxy", server.HandleProxyRequest(hub))

	log.Printf("Server started on :%s", port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}
