package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/internal/events"
	"www.github.com/prashantSj789/the_system/models"
	"www.github.com/prashantSj789/the_system/repository"
)

type QuestGenerationService struct {
	outbox repository.OutboxRepository
}

func NewQuestGenerationService(outboxRepo repository.OutboxRepository) *QuestGenerationService {
	return &QuestGenerationService{outbox: outboxRepo}
}

// RequestQuests enqueues a quest generation request for async processing.
func (s *QuestGenerationService) RequestQuests(ctx context.Context, req events.QuestGenerationRequest) error {
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	return s.outbox.Enqueue(ctx, &models.OutboxEvent{
		ID:        uuid.New(),
		EventType: events.EventQuestGenerationRequested,
		Payload:   string(data),
		Status:    "pending",
	})
}
