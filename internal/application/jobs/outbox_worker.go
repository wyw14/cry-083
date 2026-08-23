package jobs

import (
	"context"
	"math"
	"time"

	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/platform/outbox"
	"go.uber.org/zap"
)

type Publisher interface {
	Publish(context.Context, string, []byte) error
}

type Worker struct {
	queue                  outbox.Queue
	publisher              Publisher
	clock                  clock.TimeSource
	logger                 *zap.Logger
	interval               time.Duration
	batchSize, maxAttempts int
}

func NewWorker(queue outbox.Queue, publisher Publisher, clk clock.TimeSource, logger *zap.Logger) *Worker {
	return &Worker{queue: queue, publisher: publisher, clock: clk, logger: logger, interval: time.Second, batchSize: 25, maxAttempts: 5}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.runBatch(ctx)
		}
	}
}

func (w *Worker) RunInBackground(ctx context.Context) {
	go w.Run(ctx)
}
func (w *Worker) runBatch(ctx context.Context) {
	messages, err := w.queue.Claim(ctx, w.clock.UTCNow(), w.batchSize)
	if err != nil {
		if ctx.Err() == nil {
			w.logger.Warn("claim outbox", zap.Error(err))
		}
		return
	}
	for _, message := range messages {
		if err := ctx.Err(); err != nil {
			return
		}
		publishCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := w.publisher.Publish(publishCtx, message.Topic, message.Payload)
		cancel()
		if err == nil {
			if markErr := w.queue.MarkSent(ctx, message.ID); markErr != nil {
				w.logger.Warn("mark outbox sent", zap.Error(markErr))
			}
			continue
		}
		delay := time.Duration(math.Pow(2, float64(message.Attempts))) * time.Second
		if retryErr := w.queue.Retry(ctx, message.ID, err.Error(), w.clock.UTCNow().Add(delay), w.maxAttempts); retryErr != nil {
			w.logger.Warn("schedule outbox retry", zap.Error(retryErr))
		}
	}
}

type LocalPublisher struct{ logger *zap.Logger }

func NewLocalPublisher(logger *zap.Logger) *LocalPublisher { return &LocalPublisher{logger: logger} }
func (p *LocalPublisher) Publish(ctx context.Context, topic string, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.logger.Info("local event published", zap.String("topic", topic), zap.Int("payload_bytes", len(payload)))
	return nil
}
