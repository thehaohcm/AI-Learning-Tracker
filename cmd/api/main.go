package main

import (
	"context"
	"fmt"
	"log"

	"github.com/hao-nguyen/ai-learning-tracker/internal/adapter/handler/http"
	"github.com/hao-nguyen/ai-learning-tracker/internal/adapter/storage/postgres"
	"github.com/hao-nguyen/ai-learning-tracker/internal/config"
	"github.com/hao-nguyen/ai-learning-tracker/internal/core/domain"
	"github.com/hao-nguyen/ai-learning-tracker/internal/core/ports"
	"github.com/hao-nguyen/ai-learning-tracker/internal/core/service"
	"github.com/hao-nguyen/ai-learning-tracker/internal/infrastructure/ai"
	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto Migrate
	// Auto Migrate
	if err := db.AutoMigrate(&domain.User{}, &domain.Deck{}, &domain.Card{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	userRepo := postgres.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg)
	authHandler := http.NewAuthHandler(authService)

	// AI Providers
	aiProviders := make(map[string]ports.AIProvider)
	if cfg.OpenAIKey != "" {
		aiProviders["openai"] = ai.NewOpenAIProvider(cfg.OpenAIKey)
	}
	// Note: Gemini requires context, we might need to change how we init or pass background context
	// For simplicity, using background context here.
	if cfg.GeminiKey != "" {
		geminiProvider, err := ai.NewGeminiProvider(context.Background(), cfg.GeminiKey)
		if err != nil {
			log.Printf("Failed to initialize Gemini provider: %v", err)
		} else {
			aiProviders["gemini"] = geminiProvider
		}
	}

	deckRepo := postgres.NewDeckRepository(db)
	deckService := service.NewDeckService(deckRepo, aiProviders)
	deckHandler := http.NewDeckHandler(deckService)

	r := http.NewRouter(cfg, authHandler, deckHandler)

	log.Println("Starting server on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
