package http

import (
	"github.com/gin-gonic/gin"
	"github.com/hao-nguyen/ai-learning-tracker/internal/config"
)

func NewRouter(cfg *config.Config, authHandler *AuthHandler, deckHandler *DeckHandler) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)

		// Example protected route
		protected := api.Group("/")
		protected.Use(AuthMiddleware(cfg))
		protected.GET("/me", func(c *gin.Context) {
			userId, _ := c.Get("user_id")
			c.JSON(200, gin.H{"user_id": userId})
		})

		protected.POST("/decks", deckHandler.CreateDeck)
		protected.GET("/decks", deckHandler.ListDecks)
		protected.POST("/decks/:id/cards", deckHandler.AddCard)
		protected.POST("/decks/:id/generate", deckHandler.GenerateCards)
		protected.POST("/cards/:card_id/review", deckHandler.ReviewCard)
	}

	return r
}
