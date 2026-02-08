package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type OutboxRepository interface {
	Enqueue(ctx context.Context, event *models.OutboxEvent) error
	ClaimBatch(ctx context.Context, limit int) ([]models.OutboxEvent, error)
	MarkProcessed(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, errMsg string, nextAttemptAt *time.Time) error
}
