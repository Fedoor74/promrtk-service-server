package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       string
	Host       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	SslMode    string
	JWTSecret  string
}

func LoadConfig() *Config {
	// Загружаем .env файл
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Fatalf("❌ Error loading .env file: %v", err)
	}

	log.Println("✅ Successfully loaded config from .env")

	return &Config{
		Port:       getEnv("PORT"),
		Host:       getEnv("HOST"),
		DBHost:     getEnv("DB_HOST"),
		DBPort:     getEnv("DB_PORT"),
		DBUser:     getEnv("DB_USER"),
		DBPassword: getEnv("DB_PASSWORD"),
		DBName:     getEnv("DB_NAME"),
		SslMode:    getEnv("DB_SSLMODE"),
		JWTSecret:  getEnv("JWT_SECRET"),
	}
}

// getEnv получает переменную окружения или завершает программу
func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("❌ Required environment variable %s is not set in .env file", key)
	}
	return value
}
