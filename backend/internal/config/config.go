package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DatabaseURL      string
	RedisURL         string
	PrivyAppID       string
	PrivyPublicKey   string
	RPCEndpoint      string
	CustodianAddress string
	USDTAddress      string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load() // Load .env file if exists

	return &Config{
		Port:             getEnv("PORT", "8080"),
		DatabaseURL:      getEnv("DATABASE_URL", "host=localhost user=rwa_user password=rwa_password dbname=rwa_db port=5432 sslmode=disable"),
		RedisURL:         getEnv("REDIS_URL", "localhost:6379"),
		PrivyAppID:       getEnv("PRIVY_APP_ID", ""),
		PrivyPublicKey:   getEnv("PRIVY_PUBLIC_KEY", ""),
		RPCEndpoint:      getEnv("RPC_ENDPOINT", "http://localhost:8545"),
		CustodianAddress: getEnv("CUSTODIAN_ADDRESS", "0x0000000000000000000000000000000000000000"), // Default to zero or mock
		USDTAddress:      getEnv("USDT_ADDRESS", "0x0000000000000000000000000000000000000000"),      // Default to zero or mock
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
