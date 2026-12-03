package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	MongoURI      string
	MongoDatabase string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		return Config{}, fmt.Errorf("required environment variable APP_PORT is missing")
	}
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		return Config{}, fmt.Errorf("required environment variable MONGO_URI is missing")
	}
	mongoDatabase := os.Getenv("MONGO_DATABASE")
	if mongoDatabase == "" {
		return Config{}, fmt.Errorf("required environment variable MONGO_DATABASE is missing")
	}

	return Config{Port: port, MongoURI: mongoURI, MongoDatabase: mongoDatabase}, nil
}
