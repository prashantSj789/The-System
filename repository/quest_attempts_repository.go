package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type QuestAttemptRepository interface {
	Create(ctx context.Context, attempt *models.QuestAttempt) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.QuestAttempt, error)
	UpdateEvaluation(
		ctx context.Context,
		id uuid.UUID,
		aiScore float64,
		confidence float64,
		suggestedXP int,
		reasoning string,
		feedback string,
		fraud bool,
		status string,
	) error
}
