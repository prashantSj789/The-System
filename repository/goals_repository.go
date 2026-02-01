package repository

import (
	"context"
	"www.github.com/prashantSj789/the_system/models"
	"github.com/google/uuid"
)

type GoalRepository interface {
	Create(ctx context.Context, goal *models.Goal) error
	GetActiveByPlayerID(ctx context.Context, playerID uuid.UUID) ([]*models.Goal, error)
	Update(ctx context.Context, goal *models.Goal) error
}
