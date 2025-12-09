package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
)

// JWK represents a JSON Web Key for Arweave
type JWK struct {
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
	D   string `json:"d"`
	P   string `json:"p"`
	Q   string `json:"q"`
	Dp  string `json:"dp"`
	Dq  string `json:"dq"`
	Qi  string `json:"qi"`
}

func main() {
	// Generate RSA key
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		fmt.Printf("Failed to generate key: %v\n", err)
		os.Exit(1)
	}

	// Convert to JWK
	jwk := JWK{
		Kty: "RSA",
		N:   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		D:   base64.RawURLEncoding.EncodeToString(key.D.Bytes()),
		P:   base64.RawURLEncoding.EncodeToString(key.Primes[0].Bytes()),
		Q:   base64.RawURLEncoding.EncodeToString(key.Primes[1].Bytes()),
		Dp:  base64.RawURLEncoding.EncodeToString(key.Precomputed.Dp.Bytes()),
		Dq:  base64.RawURLEncoding.EncodeToString(key.Precomputed.Dq.Bytes()),
		Qi:  base64.RawURLEncoding.EncodeToString(key.Precomputed.Qinv.Bytes()),
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(jwk, "", "  ")
	if err != nil {
		fmt.Printf("Failed to marshal JWK: %v\n", err)
		os.Exit(1)
	}

	// Write to file
	if err := os.WriteFile("arweave-keyfile.json", data, 0600); err != nil {
		fmt.Printf("Failed to write keyfile: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Successfully generated arweave-keyfile.json")
}
