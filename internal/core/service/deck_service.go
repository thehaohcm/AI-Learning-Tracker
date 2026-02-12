package service

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/hao-nguyen/ai-learning-tracker/internal/core/domain"
	"github.com/hao-nguyen/ai-learning-tracker/internal/core/ports"
)

type DeckService struct {
	repo        ports.DeckRepository
	aiProviders map[string]ports.AIProvider
}

func NewDeckService(repo ports.DeckRepository, aiProviders map[string]ports.AIProvider) *DeckService {
	return &DeckService{
		repo:        repo,
		aiProviders: aiProviders,
	}
}

func (s *DeckService) CreateDeck(ctx context.Context, userID, name string) (*domain.Deck, error) {
	deck := &domain.Deck{
		ID:     uuid.New(),
		UserID: uuid.MustParse(userID),
		Name:   name,
	}
	if err := s.repo.CreateDeck(ctx, deck); err != nil {
		return nil, err
	}
	return deck, nil
}

func (s *DeckService) ListDecks(ctx context.Context, userID string) ([]domain.Deck, error) {
	return s.repo.GetDecks(ctx, userID)
}

func (s *DeckService) AddCard(ctx context.Context, deckID, front, back string) (*domain.Card, error) {
	deckIDUuid, err := uuid.Parse(deckID)
	if err != nil {
		return nil, errors.New("invalid deck id")
	}

	card := &domain.Card{
		ID:           uuid.New(),
		DeckID:       deckIDUuid,
		Front:        front,
		Back:         back,
		NextReviewAt: time.Now(),
		Interval:     0,
		EaseFactor:   2.5,
		Repetitions:  0,
	}

	if err := s.repo.CreateCard(ctx, card); err != nil {
		return nil, err
	}
	return card, nil
}

func (s *DeckService) GenerateCards(ctx context.Context, deckID, content, providerName string) ([]domain.Card, error) {
	provider, ok := s.aiProviders[providerName]
	if !ok {
		// Fallback to openai if available, or first available
		if p, ok := s.aiProviders["openai"]; ok {
			provider = p
		} else {
			return nil, errors.New("ai provider not found")
		}
	}

	// Simplification: Generating just one Question/Answer pair for MVP
	// In a real app, we'd ask for JSON array of Q/A
	qa, err := provider.GenerateQuestion(ctx, content)
	if err != nil {
		return nil, err
	}

	// Assuming the AI returns "Question: ... \n Answer: ..." or similar.
	// For MVP, we'll just put the whole response in Front/Back split or just Front.
	// Let's just put the generated text in Front and "Self-Verify" in Back for now,
	// or try to parse if possible.
	// Better: Prompt AI to return "Q: ... \n A: ..." and split it.

	front := "Generated Question based on content"
	back := qa

	return []domain.Card{
		{
			ID:           uuid.New(),
			DeckID:       uuid.MustParse(deckID),
			Front:        front + "\n\n" + content[:min(len(content), 50)] + "...", // Context
			Back:         back,
			NextReviewAt: time.Now(),
			Interval:     0,
			EaseFactor:   2.5,
			Repetitions:  0,
		},
	}, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SM-2 Algorithm
func (s *DeckService) ReviewCard(ctx context.Context, cardID string, quality int) (*domain.Card, error) {
	card, err := s.repo.GetCardByID(ctx, cardID)
	if err != nil {
		return nil, err
	}

	if quality < 0 || quality > 5 {
		return nil, errors.New("quality must be between 0 and 5")
	}

	if quality < 3 {
		card.Repetitions = 0
		card.Interval = 1
	} else {
		if card.Repetitions == 0 {
			card.Interval = 1
		} else if card.Repetitions == 1 {
			card.Interval = 6
		} else {
			card.Interval = int(math.Round(float64(card.Interval) * card.EaseFactor))
		}
		card.Repetitions++

		card.EaseFactor = card.EaseFactor + (0.1 - (5-float64(quality))*(0.08+(5-float64(quality))*0.02))
		if card.EaseFactor < 1.3 {
			card.EaseFactor = 1.3
		}
	}

	card.NextReviewAt = time.Now().AddDate(0, 0, card.Interval)

	if err := s.repo.UpdateCard(ctx, card); err != nil {
		return nil, err
	}

	return card, nil
}
