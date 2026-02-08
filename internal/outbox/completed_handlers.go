package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"www.github.com/prashantSj789/the_system/internal/domain/types"
	"www.github.com/prashantSj789/the_system/internal/events"
	"www.github.com/prashantSj789/the_system/internal/service"
	"www.github.com/prashantSj789/the_system/models"
	"www.github.com/prashantSj789/the_system/repository"
)

type CompletionHandler struct {
	quests      repository.QuestRepository
	tasks       repository.TaskRepository
	assignments repository.QuestAssignmentRepository
	attemptSvc  *service.QuestAttemptService
}

func NewCompletionHandler(
	quests repository.QuestRepository,
	tasks repository.TaskRepository,
	assignments repository.QuestAssignmentRepository,
	attemptSvc *service.QuestAttemptService,
) *CompletionHandler {
	return &CompletionHandler{
		quests:      quests,
		tasks:       tasks,
		assignments: assignments,
		attemptSvc:  attemptSvc,
	}
}

func (h *CompletionHandler) Handle(ctx context.Context, event models.OutboxEvent) error {
	switch event.EventType {
	case events.EventQuestGenerationCompleted:
		return h.handleQuestGenerationCompleted(ctx, event)
	case events.EventTaskEvaluationCompleted:
		return h.handleTaskEvaluationCompleted(ctx, event)
	default:
		return ErrNoHandler
	}
}

func (h *CompletionHandler) handleQuestGenerationCompleted(ctx context.Context, event models.OutboxEvent) error {
	var payload events.QuestGenerationResult
	if err := DecodePayload(event, &payload); err != nil {
		return err
	}

	playerID, err := uuid.Parse(payload.UserID)
	if err != nil {
		return fmt.Errorf("invalid user_id: %w", err)
	}

	now := time.Now().UTC()
	for _, q := range payload.Generated {
		questID := uuid.New()
		quest := models.Quest{
			ID:          questID,
			Type:        q.Type,
			Difficulty:  q.Difficulty,
			BaseXP:      q.BaseXP,
			StatFocus:   q.StatFocus,
			Description: q.Description,
		}
		if err := h.quests.Create(ctx, &quest); err != nil {
			return err
		}

		for _, t := range q.Tasks {
			criteriaJSON, err := json.Marshal(t.Criteria)
			if err != nil {
				return err
			}
			task := models.Task{
				ID:          uuid.New(),
				QuestID:     questID,
				Title:       t.Title,
				Description: t.Description,
				Criteria:    datatypes.JSON(criteriaJSON),
				CreatedAt:   now,
			}
			if err := h.tasks.Create(ctx, &task); err != nil {
				return err
			}
		}

		assignment := models.QuestAssignment{
			ID:           uuid.New(),
			PlayerID:     playerID,
			QuestID:      questID,
			AssignedDate: now,
			Status:       "assigned",
		}
		if err := h.assignments.Assign(ctx, &assignment); err != nil {
			return err
		}
	}

	return nil
}

func (h *CompletionHandler) handleTaskEvaluationCompleted(ctx context.Context, event models.OutboxEvent) error {
	var payload events.TaskEvaluationResult
	if err := DecodePayload(event, &payload); err != nil {
		return err
	}

	attemptID, err := uuid.Parse(payload.AttemptID)
	if err != nil {
		return fmt.Errorf("invalid attempt_id: %w", err)
	}

	outcome, err := mapOutcome(payload.Status)
	if err != nil {
		return err
	}

	fraud := len(payload.FraudFlags) > 0
	_, err = h.attemptSvc.EvaluateAndApply(ctx, service.ApplyOutcomeInput{
		AttemptID:   attemptID,
		Outcome:     outcome,
		Confidence:  payload.Confidence,
		AIScore:     payload.Confidence,
		SuggestedXP: payload.SuggestedXP,
		Reasoning:   payload.Reasoning,
		AIFeedback:  payload.Feedback,
		Fraud:       fraud,
	})
	return err
}

func mapOutcome(status string) (types.OutcomeStatus, error) {
	switch status {
	case "pass":
		return types.OutcomeSuccess, nil
	case "partial":
		return types.OutcomePartial, nil
	case "fail":
		return types.OutcomeFail, nil
	default:
		return "", fmt.Errorf("invalid evaluation status: %s", status)
	}
}
