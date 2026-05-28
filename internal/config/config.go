package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort                    string
	AppEnv                     string
	DatabaseURL                string
	JWTSecret                  string
	JWTExpiresHour             int
	FirebaseServiceAccountPath string
}

func LoadConfig() Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	jwtExpiresHour, err := strconv.Atoi(getEnv("JWT_EXPIRES_HOUR", "24"))
	if err != nil {
		jwtExpiresHour = 24
	}

	return Config{
		AppPort:                    getEnv("APP_PORT", "8080"),
		AppEnv:                     getEnv("APP_ENV", "development"),
		DatabaseURL:                getEnv("DATABASE_URL", ""),
		JWTSecret:                  getEnv("JWT_SECRET", "default_secret_key"),
		JWTExpiresHour:             jwtExpiresHour,
		FirebaseServiceAccountPath: getEnv("FIREBASE_SERVICE_ACCOUNT_PATH", "./firebase-service-account.json"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
