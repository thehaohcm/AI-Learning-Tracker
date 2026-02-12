package domain

import (
	"time"

	"github.com/google/uuid"
)

type Deck struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Name      string    `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Cards     []Card `gorm:"foreignKey:DeckID"`
}

type Card struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DeckID       uuid.UUID `gorm:"type:uuid;not null;index"`
	Front        string    `gorm:"not null"` // Question
	Back         string    `gorm:"not null"` // Answer
	NextReviewAt time.Time `gorm:"index"`
	Interval     int       `gorm:"default:0"`   // Days until next review
	EaseFactor   float64   `gorm:"default:2.5"` // SM-2 Ease Factor
	Repetitions  int       `gorm:"default:0"`   // Consecutive successful recalls
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
