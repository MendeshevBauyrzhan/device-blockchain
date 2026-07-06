package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config хранит всю конфигурацию приложения, читаемую из .env / переменных окружения.
type Config struct {
	// HTTP
	ServerPort string

	// PostgreSQL
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// Blockchain
	RPCURL             string // например http://anvil:8545
	ContractAddress    string // адрес DeviceRegistry
	OperatorPrivateKey string // приватный ключ оператора для подписи транзакций
	ChainID            int64  // 31337 для anvil/hardhat по умолчанию

	// JWT
	JWTSecret string
}

// Load читает .env файл (если есть) и переменные окружения.
func Load() (*Config, error) {
	// Не фатально, если .env отсутствует — в Docker переменные передаются напрямую
	_ = godotenv.Load()

	cfg := &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "imei_user"),
		DBPassword: getEnv("DB_PASSWORD", "imei_password"),
		DBName:     getEnv("DB_NAME", "imei_blockchain"),

		RPCURL:             getEnv("RPC_URL", "http://localhost:8545"),
		ContractAddress:    getEnv("CONTRACT_ADDRESS", ""),
		OperatorPrivateKey: getEnv("OPERATOR_PRIVATE_KEY", ""),

		JWTSecret: getEnv("JWT_SECRET", "dev-secret-change-me"),
	}

	if cfg.ContractAddress == "" {
		return nil, fmt.Errorf("CONTRACT_ADDRESS не задан — укажи адрес задеплоенного DeviceRegistry")
	}
	if cfg.OperatorPrivateKey == "" {
		return nil, fmt.Errorf("OPERATOR_PRIVATE_KEY не задан")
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
