package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hao-nguyen/ai-learning-tracker/internal/core/ports"
)

type DeckHandler struct {
	service ports.DeckService
}

func NewDeckHandler(service ports.DeckService) *DeckHandler {
	return &DeckHandler{service: service}
}

type createDeckRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *DeckHandler) CreateDeck(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req createDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deck, err := h.service.CreateDeck(c.Request.Context(), userID.(string), req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, deck)
}

func (h *DeckHandler) ListDecks(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	decks, err := h.service.ListDecks(c.Request.Context(), userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, decks)
}

type addCardRequest struct {
	Front string `json:"front" binding:"required"`
	Back  string `json:"back" binding:"required"`
}

func (h *DeckHandler) AddCard(c *gin.Context) {
	deckID := c.Param("id")
	var req addCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	card, err := h.service.AddCard(c.Request.Context(), deckID, req.Front, req.Back)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, card)
}

type generateCardsRequest struct {
	Content  string `json:"content" binding:"required"`
	Provider string `json:"provider"` // "openai" or "gemini"
}

func (h *DeckHandler) GenerateCards(c *gin.Context) {
	deckID := c.Param("id")
	var req generateCardsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider := req.Provider
	if provider == "" {
		provider = "openai" // default
	}

	cards, err := h.service.GenerateCards(c.Request.Context(), deckID, req.Content, provider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, cards)
}

type reviewCardRequest struct {
	Quality int `json:"quality" binding:"min=0,max=5"`
}

func (h *DeckHandler) ReviewCard(c *gin.Context) {
	cardID := c.Param("card_id")
	var req reviewCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	card, err := h.service.ReviewCard(c.Request.Context(), cardID, req.Quality)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, card)
}
