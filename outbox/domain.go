package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Status represents the current state of an outbox event.
type Status string

const (
	StatusPending   Status = "pending"
	StatusPublished Status = "published"
	StatusFailed    Status = "failed"
)

// Event represents an event stored in the transactional outbox.
type Event struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	AggregateType string          `json:"aggregateType" db:"aggregate_type"`
	AggregateID   string          `json:"aggregateId" db:"aggregate_id"`
	EventType     string          `json:"eventType" db:"event_type"`
	Payload       []byte          `json:"payload" db:"payload"`
	Metadata      json.RawMessage `json:"metadata" db:"metadata"`
	Status        Status          `json:"status" db:"status"`
	RetryCount    int             `json:"retryCount" db:"retry_count"`
	MaxRetries    int             `json:"maxRetries" db:"max_retries"`
	CreatedAt     time.Time       `json:"createdAt" db:"created_at"`
	PublishedAt   *time.Time      `json:"publishedAt,omitempty" db:"published_at"`
	LastError     *string         `json:"lastError,omitempty" db:"last_error"`
}

// PartitionKey returns the Kafka partition key derived from aggregate identity.
// Convention: AggregateType:AggregateID — ensures per-aggregate ordering.
func (e *Event) PartitionKey() string {
	return e.AggregateType + ":" + e.AggregateID
}

// NewEvent creates a new outbox Event with a UUIDv7 and JSON-serialised payload.
func NewEvent(aggregateID, aggregateType, eventType string, data any) (*Event, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal outbox payload: %w", err)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate outbox event id: %w", err)
	}

	return &Event{
		ID:            id,
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		EventType:     eventType,
		Payload:       payload,
		Metadata:      json.RawMessage(`{}`),
		Status:        StatusPending,
		RetryCount:    0,
		MaxRetries:    5,
		CreatedAt:     time.Now(),
	}, nil
}

// Repository defines the interface for outbox event data access.
type Repository interface {
	// Create inserts a new outbox event.
	Create(ctx context.Context, event *Event) error
	// CreateTx inserts a new outbox event within an existing transaction.
	// The tx parameter accepts *sqlx.Tx (or any compatible transaction handle).
	CreateTx(ctx context.Context, tx any, event *Event) error
	// FetchPending returns up to limit events in "pending" status.
	FetchPending(ctx context.Context, limit int) ([]*Event, error)
	// MarkPublished sets the event status to "published" with a timestamp.
	MarkPublished(ctx context.Context, id uuid.UUID) error
	// MarkFailed sets the event status to "failed" with an error message.
	MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error
	// IncrementRetry increments the retry count for the event.
	IncrementRetry(ctx context.Context, id uuid.UUID) error
	// DeletePublished removes published events older than the given time.
	DeletePublished(ctx context.Context, olderThan time.Time) (int64, error)
}
