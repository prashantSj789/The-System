package evaluation

import (
	"time"

	"www.github.com/prashantSj789/the_system/internal/domain/types"
)

// TaskOutcome is trusted input from the external AI verifier.
type TaskOutcome struct {
	TaskID          string
	UserID          string
	PlanID          string
	Difficulty      int
	OutcomeStatus   types.OutcomeStatus
	ConfidenceScore float64
	CompletedAt     time.Time
}

// EvaluationInput is the immutable input required by the rule engine.
type EvaluationInput struct {
	Outcome        TaskOutcome
	CurrentTotalXP int
	CurrentStreak  float64
}

// EvaluationResult is an immutable result of applying the domain rules.
type EvaluationResult struct {
	Outcome        TaskOutcome
	XPDelta        int
	OldTotalXP     int
	NewTotalXP     int
	OldLevel       int
	NewLevel       int
	OldStreak      float64
	NewStreak      float64
	LeveledUp      bool
	OverflowXP     int
	NextLevelXPReq int
}
