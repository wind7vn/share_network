package main

import (
	"log"
	"os"

	"github.com/wind/share_network/internal/crypto"
)

func main() {
	if _, err := os.Stat("keys/server_private.pem"); os.IsNotExist(err) {
		err := crypto.GenerateRSAKeyPair("keys/server_private.pem", "keys/server_public.pem")
		if err != nil {
			log.Fatalf("Error generating server keys: %v", err)
		}
		log.Println("Generated new server keys.")
	} else {
		log.Println("Server keys already exist, skipping generation.")
	}

	if _, err := os.Stat("keys/client_private.pem"); os.IsNotExist(err) {
		err := crypto.GenerateRSAKeyPair("keys/client_private.pem", "keys/client_public.pem")
		if err != nil {
			log.Fatalf("Error generating client keys: %v", err)
		}
		log.Println("Generated new client keys.")
	} else {
		log.Println("Client keys already exist, skipping generation.")
	}
}
