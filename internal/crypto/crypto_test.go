package crypto

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRSAEncryptionDecryption(t *testing.T) {
	// 1. Setup temporary keys
	dir := t.TempDir()
	privFile := filepath.Join(dir, "test_priv.pem")
	pubFile := filepath.Join(dir, "test_pub.pem")

	err := GenerateRSAKeyPair(privFile, pubFile)
	if err != nil {
		t.Fatalf("Failed to generate RSA keys: %v", err)
	}

	privKeyBytes, err := os.ReadFile(privFile)
	if err != nil {
		t.Fatalf("Failed to read private key: %v", err)
	}
	privKey, err := ParseRSAPrivateKey(privKeyBytes)
	if err != nil {
		t.Fatalf("Failed to parse private key: %v", err)
	}

	pubKeyBytes, err := os.ReadFile(pubFile)
	if err != nil {
		t.Fatalf("Failed to read public key: %v", err)
	}
	pubKey, err := ParseRSAPublicKey(pubKeyBytes)
	if err != nil {
		t.Fatalf("Failed to parse public key: %v", err)
	}

	// 2. Test Encrypt/Decrypt
	message := []byte("Hello, Secure Agent!")
	ciphertext, err := EncryptRSA(message, pubKey)
	if err != nil {
		t.Fatalf("EncryptRSA failed: %v", err)
	}

	plaintext, err := DecryptRSA(ciphertext, privKey)
	if err != nil {
		t.Fatalf("DecryptRSA failed: %v", err)
	}

	if !bytes.Equal(message, plaintext) {
		t.Errorf("Expected %s, got %s", message, plaintext)
	}
}

func TestAESEncryptionDecryption(t *testing.T) {
	// 1. Setup Session Key
	sessionKey := []byte("12345678901234567890123456789012") // 32 bytes

	// 2. Test Encrypt/Decrypt
	message := []byte("Hello, AES-GCM Protocol!")
	ciphertextBase64, nonceBase64, err := EncryptAES(message, sessionKey)
	if err != nil {
		t.Fatalf("EncryptAES failed: %v", err)
	}

	plaintext, err := DecryptAES(ciphertextBase64, nonceBase64, sessionKey)
	if err != nil {
		t.Fatalf("DecryptAES failed: %v", err)
	}

	if !bytes.Equal(message, plaintext) {
		t.Errorf("Expected %s, got %s", message, plaintext)
	}
}

func TestAESInvalidKeyLength(t *testing.T) {
	invalidKey := []byte("short")
	message := []byte("Test")
	_, _, err := EncryptAES(message, invalidKey)
	if err == nil {
		t.Error("Expected error for invalid key length, got nil")
	}
}

func TestLoadRSAKeys(t *testing.T) {
	dir := t.TempDir()
	privFile := filepath.Join(dir, "test_load_priv.pem")
	pubFile := filepath.Join(dir, "test_load_pub.pem")

	GenerateRSAKeyPair(privFile, pubFile)

	_, err := LoadRSAPrivateKey(privFile)
	if err != nil {
		t.Errorf("LoadRSAPrivateKey failed: %v", err)
	}

	_, err = LoadRSAPublicKey(pubFile)
	if err != nil {
		t.Errorf("LoadRSAPublicKey failed: %v", err)
	}

	// Test non-existent file
	_, err = LoadRSAPrivateKey("does-not-exist.pem")
	if err == nil {
		t.Errorf("Expected error for non-existent private key, got nil")
	}

	_, err = LoadRSAPublicKey("does-not-exist.pem")
	if err == nil {
		t.Errorf("Expected error for non-existent public key, got nil")
	}
}
