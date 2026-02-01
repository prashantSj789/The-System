package repository

import (
	"context"
	"www.github.com/prashantSj789/the_system/models"
	"github.com/google/uuid"
)

type QuestRepository interface {
	Create(ctx context.Context, quest *models.Quest) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Quest, error)
	ListByType(ctx context.Context, questType string) ([]*models.Quest, error)
}
