package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
	OpenAIKey   string
	MidtransKey string
	GinMode     string
	FreeLimit   int // number of free analyses per IP
	NewsAPIKey  string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://banjir:banjir123@127.0.0.1:5432/banjir_db?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://redis:6379"),
		OpenAIKey:   getEnv("OPENAI_API_KEY", ""),
		MidtransKey: getEnv("MIDTRANS_SERVER_KEY", ""),
		GinMode:     getEnv("GIN_MODE", "debug"),
		FreeLimit:   getEnvInt("FREE_LIMIT", 5),
		NewsAPIKey:  getEnv("NEWS_API_KEY", "bbe741d71b0249d39aa83d9d65ca4b0f"),
	}
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
