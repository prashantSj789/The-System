package streak

import "www.github.com/prashantSj789/the_system/internal/domain/types"

const (
	maxStreak        = 60.0
	partialIncrement = 0.5
)

// Engine applies streak rules deterministically.
type Engine interface {
	Apply(current float64, outcome types.OutcomeStatus) float64
}

// DefaultEngine is the standard streak implementation.
type DefaultEngine struct{}

func NewDefault() *DefaultEngine {
	return &DefaultEngine{}
}

func (e *DefaultEngine) Apply(current float64, outcome types.OutcomeStatus) float64 {
	switch outcome {
	case types.OutcomeSuccess:
		return clamp(current+1, 0, maxStreak)
	case types.OutcomePartial:
		return clamp(current+partialIncrement, 0, maxStreak)
	case types.OutcomeFail:
		return 0
	default:
		return clamp(current, 0, maxStreak)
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
