package messaging

import (
	"encoding/json"
	"time"
)

// EventEnvelope is the standard wrapper for all Kafka messages.
type EventEnvelope struct {
	Type      string          `json:"type"`
	Timestamp string          `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

// NewEventEnvelope creates a new envelope, serialising data into the Data field.
func NewEventEnvelope(eventType string, data any) (*EventEnvelope, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return &EventEnvelope{
		Type:      eventType,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Data:      raw,
	}, nil
}
