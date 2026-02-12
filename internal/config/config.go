package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	OpenAIKey  string
	GeminiKey  string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load() // Load .env if exists, ignore if not (docker)

	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "ai_learning_tracker"),
		JWTSecret:  getEnv("JWT_SECRET", "supersecretkey"),
		OpenAIKey:  getEnv("OPENAI_API_KEY", ""),
		GeminiKey:  getEnv("GEMINI_API_KEY", ""),
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
