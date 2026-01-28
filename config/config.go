package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB_URL string
}

func init() {
	godotenv.Load()
}

func LoadConfig() *Config {
	return &Config{
		DB_URL: os.Getenv("DB_URL"),
	}
}
