package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type PenaltyRepository interface {
	Create(ctx context.Context, penalty *models.Penalty) error
	ListByPlayerID(ctx context.Context, playerID uuid.UUID) ([]models.Penalty, error)
}
