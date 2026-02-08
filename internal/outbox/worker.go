package outbox

import (
	"context"
	"time"
)

type Worker struct {
	dispatcher *Dispatcher
	interval   time.Duration
	batchSize  int
}

func NewWorker(dispatcher *Dispatcher, interval time.Duration, batchSize int) *Worker {
	return &Worker{
		dispatcher: dispatcher,
		interval:   interval,
		batchSize:  batchSize,
	}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = w.dispatcher.ProcessOnce(ctx, w.batchSize)
		}
	}
}
