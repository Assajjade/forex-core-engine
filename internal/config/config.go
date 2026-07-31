package config

import (
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
}

LoadConfig loads environment variables from .env file
func LoadConfig() (*Config, error) {
	_ = godotenv.Load() // Abaikan error jika file .env tidak ada (bisa pakai env OS langsung)
	
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@localhost:5432/forex_db?sslmode=disable"
	}

	return &Config{
		DatabaseURL: dbURL,
	}, nil
}