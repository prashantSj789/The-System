package outbox

import (
	"context"
	"time"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/internal/ai"
	"www.github.com/prashantSj789/the_system/internal/events"
	"www.github.com/prashantSj789/the_system/models"
	"www.github.com/prashantSj789/the_system/repository"
)

type AIRequestHandler struct {
	aiClient *ai.Client
	outbox   repository.OutboxRepository
}

func NewAIRequestHandler(aiClient *ai.Client, outbox repository.OutboxRepository) *AIRequestHandler {
	return &AIRequestHandler{
		aiClient: aiClient,
		outbox:   outbox,
	}
}

func (h *AIRequestHandler) Handle(ctx context.Context, event models.OutboxEvent) error {
	switch event.EventType {
	case events.EventQuestGenerationRequested:
		return h.handleQuestGeneration(ctx, event)
	case events.EventTaskEvaluationRequested:
		return h.handleTaskEvaluation(ctx, event)
	default:
		return ErrNoHandler
	}
}

func (h *AIRequestHandler) handleQuestGeneration(ctx context.Context, event models.OutboxEvent) error {
	var payload events.QuestGenerationRequest
	if err := DecodePayload(event, &payload); err != nil {
		return err
	}

	result, err := h.aiClient.GenerateQuests(ctx, payload)
	if err != nil {
		return err
	}

	result.GeneratedAt = time.Now().UTC()
	outPayload, err := EncodePayload(result)
	if err != nil {
		return err
	}

	return h.outbox.Enqueue(ctx, &models.OutboxEvent{
		ID:        uuid.New(),
		EventType: events.EventQuestGenerationCompleted,
		Payload:   outPayload,
		Status:    "pending",
	})
}

func (h *AIRequestHandler) handleTaskEvaluation(ctx context.Context, event models.OutboxEvent) error {
	var payload events.TaskEvaluationRequest
	if err := DecodePayload(event, &payload); err != nil {
		return err
	}

	result, err := h.aiClient.EvaluateTask(ctx, payload)
	if err != nil {
		return err
	}

	result.EvaluatedAt = time.Now().UTC()
	outPayload, err := EncodePayload(result)
	if err != nil {
		return err
	}

	return h.outbox.Enqueue(ctx, &models.OutboxEvent{
		ID:        uuid.New(),
		EventType: events.EventTaskEvaluationCompleted,
		Payload:   outPayload,
		Status:    "pending",
	})
}
