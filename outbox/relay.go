package outbox

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/Exam-Online-Project/go-pkg/config"
	"github.com/Exam-Online-Project/go-pkg/logger"
	"github.com/Exam-Online-Project/go-pkg/messaging"
)

// Relay polls outbox events from the database and publishes them to Kafka.
type Relay struct {
	repo        Repository
	producer    *messaging.Producer
	cfg         config.OutboxConfig
	log         *logger.Logger
	stopCh      chan struct{}
	doneCh      chan struct{}
	backoffStep int
}

// NewRelay creates a new outbox relay.
func NewRelay(repo Repository, producer *messaging.Producer, cfg config.OutboxConfig, log *logger.Logger) *Relay {
	return &Relay{
		repo:     repo,
		producer: producer,
		cfg:      cfg,
		log:      log,
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
}

// Start begins the relay polling loop in a background goroutine.
func (r *Relay) Start() {
	go r.run()
}

// Stop signals the relay to stop and waits for it to finish.
func (r *Relay) Stop() {
	close(r.stopCh)
	<-r.doneCh
}

func (r *Relay) run() {
	defer close(r.doneCh)

	r.log.Info("Outbox relay started",
		zap.Duration("pollInterval", r.cfg.PollInterval),
		zap.Int("batchSize", r.cfg.BatchSize),
	)

	ticker := time.NewTicker(r.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-r.stopCh:
			r.log.Info("Outbox relay stopped")
			return
		case <-ticker.C:
			r.publishPendingEvents()
		}
	}
}

func (r *Relay) publishPendingEvents() {
	ctx := context.Background()

	events, err := r.repo.FetchPending(ctx, r.cfg.BatchSize)
	if err != nil {
		r.log.Error("Failed to fetch pending outbox events", zap.Error(err))
		return
	}

	if r.producer == nil {
		r.log.Warn("Outbox relay skipping publish: producer is nil")
		return
	}

	for _, event := range events {
		envelope := messaging.EventEnvelope{
			Type:      event.EventType,
			Timestamp: event.CreatedAt.UTC().Format(time.RFC3339),
			Data:      event.Payload,
		}

		data, err := json.Marshal(envelope)
		if err != nil {
			r.log.Error("Failed to marshal outbox event", zap.Error(err))
			if markErr := r.repo.MarkFailed(ctx, event.ID, err.Error()); markErr != nil {
				r.log.Error("Failed to mark outbox event as failed", zap.Error(markErr))
			}
			continue
		}

		if err := r.producer.PublishRaw(event.PartitionKey(), data,
			sarama.RecordHeader{Key: []byte("event_id"), Value: []byte(event.ID.String())},
		); err != nil {
			r.log.Error("Failed to publish outbox event",
				zap.String("eventType", event.EventType),
				zap.Int("retryCount", event.RetryCount),
				zap.Error(err),
			)

			// Increment retry; mark failed when max retries exceeded.
			if incrErr := r.repo.IncrementRetry(ctx, event.ID); incrErr != nil {
				r.log.Error("Failed to increment outbox event retry", zap.Error(incrErr))
			}
			if event.RetryCount+1 >= event.MaxRetries {
				if markErr := r.repo.MarkFailed(ctx, event.ID, err.Error()); markErr != nil {
					r.log.Error("Failed to mark outbox event as failed", zap.Error(markErr))
				}
			}

			// Exponential backoff.
			r.backoffStep++
			delay := backoffDuration(r.backoffStep)
			r.log.Warn("Outbox relay backing off",
				zap.Duration("delay", delay),
				zap.Int("backoffStep", r.backoffStep),
			)
			select {
			case <-r.stopCh:
				return
			case <-time.After(delay):
			}
			continue
		}

		// Publish succeeded — reset backoff.
		r.backoffStep = 0

		if err := r.repo.MarkPublished(ctx, event.ID); err != nil {
			r.log.Error("Failed to mark outbox event as published", zap.Error(err))
		}

		r.log.Debug("Published outbox event",
			zap.String("eventType", event.EventType),
			zap.String("aggregateId", event.AggregateID),
		)
	}
}

// backoffDuration returns an exponential backoff duration capped at 60 seconds.
func backoffDuration(step int) time.Duration {
	const maxBackoff = 60 * time.Second
	d := time.Duration(math.Pow(2, float64(step-1))) * time.Second
	if d > maxBackoff {
		return maxBackoff
	}
	return d
}
