package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type QuestAssignmentRepository interface {
	Assign(ctx context.Context, assignment *models.QuestAssignment) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.QuestAssignment, error)
	GetTodayByPlayerID(ctx context.Context, playerID uuid.UUID) ([]*models.QuestAssignment, error)
	ListByPlayerID(ctx context.Context, playerID uuid.UUID) ([]*models.QuestAssignment, error)
	UpdateStatus(ctx context.Context, assignmentID uuid.UUID, status string) error
}
