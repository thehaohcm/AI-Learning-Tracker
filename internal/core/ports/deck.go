package ports

import (
	"context"

	"github.com/hao-nguyen/ai-learning-tracker/internal/core/domain"
)

type DeckRepository interface {
	CreateDeck(ctx context.Context, deck *domain.Deck) error
	GetDecks(ctx context.Context, userID string) ([]domain.Deck, error)
	GetDeckByID(ctx context.Context, deckID string) (*domain.Deck, error)
	CreateCard(ctx context.Context, card *domain.Card) error
	GetCardsDue(ctx context.Context, userID string) ([]domain.Card, error)
	GetCardByID(ctx context.Context, cardID string) (*domain.Card, error)
	UpdateCard(ctx context.Context, card *domain.Card) error
}

type DeckService interface {
	CreateDeck(ctx context.Context, userID, name string) (*domain.Deck, error)
	ListDecks(ctx context.Context, userID string) ([]domain.Deck, error)
	AddCard(ctx context.Context, deckID, front, back string) (*domain.Card, error)
	GenerateCards(ctx context.Context, deckID, content, provider string) ([]domain.Card, error)
	ReviewCard(ctx context.Context, cardID string, quality int) (*domain.Card, error) // quality: 0-5
}
