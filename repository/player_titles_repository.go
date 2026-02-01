package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type PlayerTitleRepository interface {
	Assign(ctx context.Context, playerID, titleID uuid.UUID) error
	ListByPlayerID(ctx context.Context, playerID uuid.UUID) ([]models.Title, error)
}
