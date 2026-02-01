package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type PlayerStatsRepository interface {
	Create(ctx context.Context, stats *models.PlayerStats) error
	GetByPlayerID(ctx context.Context, playerID uuid.UUID) (*models.PlayerStats, error)
	Update(ctx context.Context, stats *models.PlayerStats) error
}
