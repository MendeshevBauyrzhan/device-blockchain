package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort string

	// db
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// blockchain
	RPCURL             string
	ContractAddress    string
	OperatorPrivateKey string
	ChainID            int64

	JWTSecret string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		DBHost:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "user"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "device_blockchain"),

		RPCURL:             getEnv("RPC_URL", "http://localhost:8545"),
		ContractAddress:    getEnv("CONTRACT_ADDRESS", ""),
		OperatorPrivateKey: getEnv("OPERATOR_PRIVATE_KEY", ""),

		JWTSecret: getEnv("JWT_SECRET", "dev-secret-change-me"),
	}

	if cfg.ContractAddress == "" {
		return nil, fmt.Errorf("CONTRACT_ADDRESS required but not provided!")
	}
	if cfg.OperatorPrivateKey == "" {
		return nil, fmt.Errorf("OPERATOR_PRIVATE_KEY required but not provided!")
	}

	return cfg, nil
}

func (c *Config) DBConnString() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
