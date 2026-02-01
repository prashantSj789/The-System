package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type TitleRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.Title, error)
	ListAll(ctx context.Context) ([]models.Title, error)
}
