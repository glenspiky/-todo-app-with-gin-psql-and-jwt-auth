package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
}

func Load() (*Config, error) {
	var err error = godotenv.Load()

	if err != nil {
		log.Println("Worning .env file not found, using environment variables")
	}

	var config *Config = &Config{
		DatabaseURL: os.Getenv("DatabaseURL"),
		Port:        os.Getenv("Port"),
	}

	return config, nil
}
