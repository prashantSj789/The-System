package models

import (
	"time"

	"github.com/google/uuid"
)

type Player struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Level         int
	TotalXP       int
	Rank          string
	CurrentStreak float64

	Titles []Title `gorm:"many2many:player_titles"`
}

type PlayerStats struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	PlayerID uuid.UUID `gorm:"type:uuid;uniqueIndex"`

	Strength     int
	Agility      int
	Intelligence int
	Discipline   int
	Focus        int
}
type Goal struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	PlayerID uuid.UUID `gorm:"type:uuid;index"`

	Title    string
	Category string
	Target   string
	Priority int
	Active   bool
}
type Quest struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Type       string // daily, weekly, penalty
	Difficulty int
	BaseXP     int
	StatFocus  string

	Description string
}
type QuestAssignment struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	PlayerID uuid.UUID `gorm:"type:uuid;index"`
	QuestID  uuid.UUID `gorm:"type:uuid;index"`

	AssignedDate time.Time
	Status       string // assigned, completed, missed
}
type QuestAttempt struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	PlayerID          uuid.UUID `gorm:"type:uuid;index"`
	QuestAssignmentID uuid.UUID `gorm:"type:uuid;index"`
	TaskID            uuid.UUID `gorm:"type:uuid;index"`

	Proof       string
	AIScore     float64
	Confidence  float64
	SuggestedXP int
	Reasoning   string
	AIFeedback  string
	FraudFlag   bool
	Status      string // pending, approved, rejected

	CreatedAt time.Time
}
type XPTransaction struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	PlayerID uuid.UUID `gorm:"type:uuid;index"`

	DeltaXP int
	Reason  string

	CreatedAt time.Time
}
type Penalty struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	PlayerID uuid.UUID `gorm:"type:uuid;index"`

	Type   string // xp_loss, stat_decay, forced_quest
	Value  int
	Reason string

	CreatedAt time.Time
}
type Title struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Name        string
	Description string
}
