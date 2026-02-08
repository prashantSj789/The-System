package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// Task is an AI-generated task within a quest.
type Task struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	QuestID uuid.UUID `gorm:"type:uuid;index"`

	Title       string
	Description string
	Criteria    datatypes.JSON

	CreatedAt time.Time
}
