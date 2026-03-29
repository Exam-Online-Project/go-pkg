package inbox

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Status represents the current state of an inbox event.
type Status string

const (
	StatusReceived   Status = "received"
	StatusDispatched Status = "dispatched"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
)

// Event represents an event stored in the transactional inbox.
type Event struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	EventID       string     `json:"eventId" db:"event_id"`
	SourceService string     `json:"sourceService" db:"source_service"`
	EventType     string     `json:"eventType" db:"event_type"`
	Payload       []byte     `json:"payload" db:"payload"`
	Status        Status     `json:"status" db:"status"`
	RetryCount    int        `json:"retryCount" db:"retry_count"`
	ErrorMessage  *string    `json:"errorMessage,omitempty" db:"error_message"`
	ReceivedAt    time.Time  `json:"receivedAt" db:"received_at"`
	ProcessedAt   *time.Time `json:"processedAt,omitempty" db:"processed_at"`
}

// Repository defines the interface for inbox event data access.
type Repository interface {
	// Insert stores a new inbox event. Returns (true, nil) if inserted,
	// (false, nil) if a duplicate was detected (idempotency).
	Insert(ctx context.Context, event *Event) (bool, error)
	// Exists checks whether an event with the given ID already exists.
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	// FetchPending returns up to limit events in "received" status.
	FetchPending(ctx context.Context, limit int) ([]*Event, error)
	// MarkDispatched sets the event status to "dispatched".
	MarkDispatched(ctx context.Context, id uuid.UUID) error
	// MarkCompleted sets the event status to "completed" with a processed timestamp.
	MarkCompleted(ctx context.Context, id uuid.UUID) error
	// MarkFailed sets the event status to "failed" with an error message.
	MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error
}
