package inbox

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/Exam-Online-Project/go-pkg/config"
	"github.com/Exam-Online-Project/go-pkg/logger"
)

// EventHandler processes a specific type of inbox event.
type EventHandler func(ctx context.Context, event *Event) error

// Processor polls the inbox table and dispatches events to registered handlers.
type Processor struct {
	repo     Repository
	handlers map[string]EventHandler
	cfg      config.InboxConfig
	log      *logger.Logger
}

// NewProcessor creates a new inbox processor.
func NewProcessor(repo Repository, cfg config.InboxConfig, log *logger.Logger) *Processor {
	return &Processor{
		repo:     repo,
		handlers: make(map[string]EventHandler),
		cfg:      cfg,
		log:      log,
	}
}

// RegisterHandler registers a handler for a specific event type.
func (p *Processor) RegisterHandler(eventType string, handler EventHandler) {
	p.handlers[eventType] = handler
}

// Start begins the processor polling loop. Blocks until ctx is cancelled.
func (p *Processor) Start(ctx context.Context) {
	p.log.Info("Inbox processor started",
		zap.Duration("pollInterval", p.cfg.PollInterval),
		zap.Int("batchSize", p.cfg.BatchSize),
	)

	ticker := time.NewTicker(p.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.log.Info("Inbox processor stopped")
			return
		case <-ticker.C:
			p.processPendingEvents(ctx)
		}
	}
}

func (p *Processor) processPendingEvents(ctx context.Context) {
	events, err := p.repo.FetchPending(ctx, p.cfg.BatchSize)
	if err != nil {
		p.log.Error("Failed to get pending inbox events", zap.Error(err))
		return
	}

	for _, event := range events {
		handler, ok := p.handlers[event.EventType]
		if !ok {
			p.log.Warn("No handler registered for event type",
				zap.String("eventType", event.EventType),
			)
			continue
		}

		// Mark as dispatched before processing.
		if err := p.repo.MarkDispatched(ctx, event.ID); err != nil {
			p.log.Error("Failed to mark inbox event as dispatched", zap.Error(err))
			continue
		}

		// Process the event.
		if err := handler(ctx, event); err != nil {
			p.log.Error("Failed to process inbox event",
				zap.String("eventType", event.EventType),
				zap.Error(err),
			)
			if markErr := p.repo.MarkFailed(ctx, event.ID, err.Error()); markErr != nil {
				p.log.Error("Failed to mark inbox event as failed", zap.Error(markErr))
			}
			continue
		}

		// Mark as completed.
		if err := p.repo.MarkCompleted(ctx, event.ID); err != nil {
			p.log.Error("Failed to mark inbox event as completed", zap.Error(err))
		}

		p.log.Debug("Processed inbox event",
			zap.String("eventType", event.EventType),
		)
	}
}
