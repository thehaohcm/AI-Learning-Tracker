package postgres

import (
	"context"
	"time"

	"github.com/hao-nguyen/ai-learning-tracker/internal/core/domain"
	"gorm.io/gorm"
)

type DeckRepository struct {
	db *gorm.DB
}

func NewDeckRepository(db *gorm.DB) *DeckRepository {
	return &DeckRepository{db: db}
}

func (r *DeckRepository) CreateDeck(ctx context.Context, deck *domain.Deck) error {
	return r.db.WithContext(ctx).Create(deck).Error
}

func (r *DeckRepository) GetDecks(ctx context.Context, userID string) ([]domain.Deck, error) {
	var decks []domain.Deck
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&decks).Error; err != nil {
		return nil, err
	}
	return decks, nil
}

func (r *DeckRepository) GetDeckByID(ctx context.Context, deckID string) (*domain.Deck, error) {
	var deck domain.Deck
	if err := r.db.WithContext(ctx).Where("id = ?", deckID).First(&deck).Error; err != nil {
		return nil, err
	}
	return &deck, nil
}

func (r *DeckRepository) CreateCard(ctx context.Context, card *domain.Card) error {
	return r.db.WithContext(ctx).Create(card).Error
}

func (r *DeckRepository) GetCardsDue(ctx context.Context, userID string) ([]domain.Card, error) {
	// Join decks to filter by user_id
	var cards []domain.Card
	err := r.db.WithContext(ctx).
		Joins("JOIN decks ON decks.id = cards.deck_id").
		Where("decks.user_id = ? AND cards.next_review_at <= ?", userID, time.Now()).
		Find(&cards).Error
	return cards, err
}

func (r *DeckRepository) GetCardByID(ctx context.Context, cardID string) (*domain.Card, error) {
	var card domain.Card
	if err := r.db.WithContext(ctx).Where("id = ?", cardID).First(&card).Error; err != nil {
		return nil, err
	}
	return &card, nil
}

func (r *DeckRepository) UpdateCard(ctx context.Context, card *domain.Card) error {
	return r.db.WithContext(ctx).Save(card).Error
}
