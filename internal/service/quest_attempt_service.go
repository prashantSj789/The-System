package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/internal/domain/evaluation"
	"www.github.com/prashantSj789/the_system/internal/domain/types"
	"www.github.com/prashantSj789/the_system/models"
	"www.github.com/prashantSj789/the_system/repository"
)

type QuestAttemptService struct {
	attempts    repository.QuestAttemptRepository
	assignments repository.QuestAssignmentRepository
	quests      repository.QuestRepository
	players     repository.PlayerRepository
	xpTx        repository.XPTransactionRepository
	evaluator   evaluation.Engine
}

func NewQuestAttemptService(
	attempts repository.QuestAttemptRepository,
	assignments repository.QuestAssignmentRepository,
	quests repository.QuestRepository,
	players repository.PlayerRepository,
	xpTx repository.XPTransactionRepository,
	evaluator evaluation.Engine,
) *QuestAttemptService {
	return &QuestAttemptService{
		attempts:    attempts,
		assignments: assignments,
		quests:      quests,
		players:     players,
		xpTx:        xpTx,
		evaluator:   evaluator,
	}
}

type ApplyOutcomeInput struct {
	AttemptID   uuid.UUID
	Outcome     types.OutcomeStatus
	Confidence  float64
	AIScore     float64
	SuggestedXP int
	Reasoning   string
	AIFeedback  string
	Fraud       bool
}

func (s *QuestAttemptService) EvaluateAndApply(ctx context.Context, input ApplyOutcomeInput) (*evaluation.EvaluationResult, error) {
	attempt, err := s.attempts.GetByID(ctx, input.AttemptID)
	if err != nil {
		return nil, err
	}

	assignment, err := s.assignments.GetByID(ctx, attempt.QuestAssignmentID)
	if err != nil {
		return nil, err
	}

	quest, err := s.quests.GetByID(ctx, assignment.QuestID)
	if err != nil {
		return nil, err
	}

	player, err := s.players.GetByID(ctx, assignment.PlayerID)
	if err != nil {
		return nil, err
	}

	outcome := evaluation.TaskOutcome{
		TaskID:          attempt.ID.String(),
		UserID:          assignment.PlayerID.String(),
		PlanID:          quest.ID.String(),
		Difficulty:      quest.Difficulty,
		OutcomeStatus:   input.Outcome,
		ConfidenceScore: input.Confidence,
		CompletedAt:     time.Now().UTC(),
	}

	result, err := s.evaluator.Evaluate(evaluation.EvaluationInput{
		Outcome:        outcome,
		CurrentTotalXP: player.TotalXP,
		CurrentStreak:  player.CurrentStreak,
	})
	if err != nil {
		return nil, err
	}

	status := "approved"
	if input.Fraud || input.Outcome == types.OutcomeFail {
		status = "rejected"
	}

	if err := s.attempts.UpdateEvaluation(
		ctx,
		attempt.ID,
		input.AIScore,
		input.Confidence,
		input.SuggestedXP,
		input.Reasoning,
		input.AIFeedback,
		input.Fraud,
		status,
	); err != nil {
		return nil, err
	}

	assignmentStatus := "completed"
	if input.Outcome == types.OutcomeFail {
		assignmentStatus = "missed"
	}
	if err := s.assignments.UpdateStatus(ctx, assignment.ID, assignmentStatus); err != nil {
		return nil, err
	}

	player.TotalXP = result.NewTotalXP
	player.Level = result.NewLevel
	player.CurrentStreak = result.NewStreak
	if err := s.players.Update(ctx, player); err != nil {
		return nil, err
	}

	reason := fmt.Sprintf("quest_attempt:%s", attempt.ID.String())
	if err := s.xpTx.Add(ctx, models.XPTransaction{
		ID:        uuid.New(),
		PlayerID:  player.ID,
		DeltaXP:   result.XPDelta,
		Reason:    reason,
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		return nil, err
	}

	return &result, nil
}
