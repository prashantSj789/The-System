package models

import (
	"time"

	"github.com/google/uuid"
)

// OutboxEvent is a durable event used for async processing.
type OutboxEvent struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	EventType     string    `gorm:"index"`
	Payload       string    `gorm:"type:jsonb"`
	Status        string    `gorm:"index"`
	Attempts      int
	NextAttemptAt *time.Time `gorm:"index"`
	LockedAt      *time.Time
	ProcessedAt   *time.Time
	LastError     string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
