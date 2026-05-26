package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
)

type Config struct {
	PORT string
	ENV  string

	DATABASE_URL string
	JWT_SECRET   string

	READ_TIMEOUT  int
	WRITE_TIMEOUT int
}

func LoadConfig() *Config {

	if os.Getenv("ENV") != "production" {

		err := godotenv.Load()

		if err != nil {
			log.Println("No .env file found")
		}
	}

	return &Config{
		PORT: getEnv("PORT", "8080"),
		ENV:  getEnv("ENV", "development"),

		DATABASE_URL: mustGetEnv("DATABASE_URL"),
		JWT_SECRET:   mustGetEnv("JWT_SECRET"),

		READ_TIMEOUT:  getEnvAsInt("READ_TIMEOUT", 30),
		WRITE_TIMEOUT: getEnvAsInt("WRITE_TIMEOUT", 30),
	}
}

func getEnv(key string, fallback string) string {

	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

func mustGetEnv(key string) string {

	value := os.Getenv(key)

	if value == "" {
		log.Fatalf("Missing required environment variable: %s", key)
	}

	return value
}

func getEnvAsInt(key string, fallback int) int {

	valueStr := os.Getenv(key)

	if valueStr == "" {
		return fallback
	}

	value, err := strconv.Atoi(valueStr)

	if err != nil {
		log.Fatalf("Invalid integer value for %s", key)
	}

	return value
}
