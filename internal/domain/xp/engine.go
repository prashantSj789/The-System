package xp

import (
	"math"

	"www.github.com/prashantSj789/the_system/internal/domain/types"
)

const (
	maxRewardXP  = 2000
	maxPenalty  = -1000
	minDifficulty = 1
	maxDifficulty = 10
)

// Engine calculates XP deltas deterministically.
type Engine interface {
	CalculateDelta(difficulty int, outcome types.OutcomeStatus, confidence float64, streak float64) int
}

// DefaultEngine is the standard XP calculation implementation.
type DefaultEngine struct{}

func NewDefault() *DefaultEngine {
	return &DefaultEngine{}
}

// CalculateDelta applies outcome, confidence, and streak modifiers.
// Formula (before caps):
// base = difficulty * 100
// outcomeMultiplier: SUCCESS=1.0, PARTIAL=0.5, FAIL=-0.6
// confidenceMultiplier: 0.5..1.0
// streakBonus: +2% per streak, capped at +50%
func (e *DefaultEngine) CalculateDelta(difficulty int, outcome types.OutcomeStatus, confidence float64, streak float64) int {
	difficulty = clampInt(difficulty, minDifficulty, maxDifficulty)
	confidence = clamp(confidence, 0, 1)
	streak = clamp(streak, 0, 60)

	base := float64(difficulty * 100)
	outcomeMultiplier := outcomeFactor(outcome)
	confidenceMultiplier := 0.5 + (0.5 * confidence)
	streakMultiplier := 1.0 + math.Min(streak*0.02, 0.50)

	delta := base * outcomeMultiplier * confidenceMultiplier * streakMultiplier
	return clampInt(int(math.Round(delta)), maxPenalty, maxRewardXP)
}

func outcomeFactor(outcome types.OutcomeStatus) float64 {
	switch outcome {
	case types.OutcomeSuccess:
		return 1.0
	case types.OutcomePartial:
		return 0.5
	case types.OutcomeFail:
		return -0.6
	default:
		return 0
	}
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
