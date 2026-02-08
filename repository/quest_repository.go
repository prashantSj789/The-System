package repository

import (
	"context"
	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type QuestRepository interface {
	Create(ctx context.Context, quest *models.Quest) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Quest, error)
	ListByIDs(ctx context.Context, ids []uuid.UUID) ([]models.Quest, error)
	ListByType(ctx context.Context, questType string) ([]*models.Quest, error)
}
