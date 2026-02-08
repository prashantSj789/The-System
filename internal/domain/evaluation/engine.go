package evaluation

import (
	"errors"

	"www.github.com/prashantSj789/the_system/internal/domain/level"
	"www.github.com/prashantSj789/the_system/internal/domain/streak"
	"www.github.com/prashantSj789/the_system/internal/domain/types"
	"www.github.com/prashantSj789/the_system/internal/domain/xp"
)

var (
	ErrInvalidOutcome = errors.New("invalid outcome")
)

// Engine evaluates a TaskOutcome and returns a deterministic result.
type Engine interface {
	Evaluate(input EvaluationInput) (EvaluationResult, error)
}

// DefaultEngine composes XP, Streak, and Level engines.
type DefaultEngine struct {
	xp     xp.Engine
	streak streak.Engine
}

func NewDefault(xpEngine xp.Engine, streakEngine streak.Engine) *DefaultEngine {
	return &DefaultEngine{
		xp:     xpEngine,
		streak: streakEngine,
	}
}

func (e *DefaultEngine) Evaluate(input EvaluationInput) (EvaluationResult, error) {
	if input.Outcome.OutcomeStatus != types.OutcomeSuccess &&
		input.Outcome.OutcomeStatus != types.OutcomePartial &&
		input.Outcome.OutcomeStatus != types.OutcomeFail {
		return EvaluationResult{}, ErrInvalidOutcome
	}

	oldTotal := input.CurrentTotalXP
	oldLevel := level.LevelForTotalXP(oldTotal)
	oldStreak := input.CurrentStreak

	newStreak := e.streak.Apply(oldStreak, input.Outcome.OutcomeStatus)
	delta := e.xp.CalculateDelta(
		input.Outcome.Difficulty,
		input.Outcome.OutcomeStatus,
		input.Outcome.ConfidenceScore,
		newStreak,
	)

	newTotal := oldTotal + delta
	if newTotal < 0 {
		newTotal = 0
	}

	progress := level.ProgressForTotalXP(newTotal)

	return EvaluationResult{
		Outcome:        input.Outcome,
		XPDelta:        delta,
		OldTotalXP:     oldTotal,
		NewTotalXP:     newTotal,
		OldLevel:       oldLevel,
		NewLevel:       progress.Level,
		OldStreak:      oldStreak,
		NewStreak:      newStreak,
		LeveledUp:      progress.Level > oldLevel,
		OverflowXP:     progress.OverflowXP,
		NextLevelXPReq: progress.NextLevelXP,
	}, nil
}
