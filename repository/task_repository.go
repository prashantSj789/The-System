package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type TaskRepository interface {
	Create(ctx context.Context, task *models.Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Task, error)
	ListByQuestID(ctx context.Context, questID uuid.UUID) ([]models.Task, error)
}
