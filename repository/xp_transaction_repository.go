package repository

import (
	"context"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/models"
)

type XPTransactionRepository interface {
	Add(ctx context.Context, tx models.XPTransaction) error
	GetTotalXPByPlayerID(ctx context.Context, playerID uuid.UUID) (int, error)
	ListByPlayerID(ctx context.Context, playerID uuid.UUID) ([]models.XPTransaction, error)
}
