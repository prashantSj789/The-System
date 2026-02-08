package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"www.github.com/prashantSj789/the_system/models"
)

const (
	outboxStatusPending    = "pending"
	outboxStatusProcessing = "processing"
	outboxStatusProcessed  = "processed"
	outboxStatusFailed     = "failed"
)

type GormOutboxRepository struct {
	db *gorm.DB
}

func NewOutboxRepository(db *gorm.DB) *GormOutboxRepository {
	return &GormOutboxRepository{db: db}
}

func (r *GormOutboxRepository) Enqueue(ctx context.Context, event *models.OutboxEvent) error {
	ensureUUID(&event.ID)
	if event.Status == "" {
		event.Status = outboxStatusPending
	}
	return r.db.WithContext(ctx).Create(event).Error
}

// ClaimBatch locks and returns a batch of pending events.
func (r *GormOutboxRepository) ClaimBatch(ctx context.Context, limit int) ([]models.OutboxEvent, error) {
	var events []models.OutboxEvent
	now := time.Now().UTC()

	return events, r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`
			SELECT * FROM outbox_events
			WHERE status = ? AND (next_attempt_at IS NULL OR next_attempt_at <= ?)
			ORDER BY created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT ?
		`, outboxStatusPending, now, limit).Scan(&events).Error; err != nil {
			return err
		}

		if len(events) == 0 {
			return nil
		}

		ids := make([]uuid.UUID, 0, len(events))
		for i := range events {
			ids = append(ids, events[i].ID)
		}

		if err := tx.Model(&models.OutboxEvent{}).
			Where("id IN ?", ids).
			Updates(map[string]interface{}{
				"status":    outboxStatusProcessing,
				"locked_at": now,
			}).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *GormOutboxRepository) MarkProcessed(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&models.OutboxEvent{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       outboxStatusProcessed,
			"processed_at": now,
			"locked_at":    nil,
		}).Error
}

func (r *GormOutboxRepository) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string, nextAttemptAt *time.Time) error {
	status := outboxStatusFailed
	if nextAttemptAt != nil {
		status = outboxStatusPending
	}
	return r.db.WithContext(ctx).
		Model(&models.OutboxEvent{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":          status,
			"last_error":      errMsg,
			"next_attempt_at": nextAttemptAt,
			"locked_at":       nil,
			"attempts":        gorm.Expr("attempts + 1"),
		}).Error
}
