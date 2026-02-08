package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"www.github.com/prashantSj789/the_system/models"
	"www.github.com/prashantSj789/the_system/repository"
)

var (
	ErrNoHandler = errors.New("no handler for event type")
)

type Handler interface {
	Handle(ctx context.Context, event models.OutboxEvent) error
}

type Dispatcher struct {
	repo        repository.OutboxRepository
	handlers    map[string]Handler
	maxAttempts int
	backoff     time.Duration
}

func NewDispatcher(repo repository.OutboxRepository) *Dispatcher {
	return &Dispatcher{
		repo:        repo,
		handlers:    map[string]Handler{},
		maxAttempts: 5,
		backoff:     30 * time.Second,
	}
}

func (d *Dispatcher) Register(eventType string, handler Handler) {
	d.handlers[eventType] = handler
}

func (d *Dispatcher) ProcessOnce(ctx context.Context, batch int) error {
	events, err := d.repo.ClaimBatch(ctx, batch)
	if err != nil {
		return err
	}
	for _, event := range events {
		handler := d.handlers[event.EventType]
		if handler == nil {
			_ = d.repo.MarkFailed(ctx, event.ID, ErrNoHandler.Error(), nextAttempt(event, d.backoff))
			continue
		}

		if err := handler.Handle(ctx, event); err != nil {
			_ = d.repo.MarkFailed(ctx, event.ID, err.Error(), nextAttempt(event, d.backoff))
			continue
		}

		if err := d.repo.MarkProcessed(ctx, event.ID); err != nil {
			return err
		}
	}
	return nil
}

func nextAttempt(event models.OutboxEvent, backoff time.Duration) *time.Time {
	if event.Attempts >= 4 {
		return nil
	}
	next := time.Now().UTC().Add(backoff)
	return &next
}

func DecodePayload[T any](event models.OutboxEvent, out *T) error {
	return json.Unmarshal([]byte(event.Payload), out)
}

func EncodePayload(payload any) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
