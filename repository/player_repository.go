package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type PlayerRepository interface {
	Create(ctx context.Context, player *models.Player) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Player, error)
	Update(ctx context.Context, player *models.Player) error
}
