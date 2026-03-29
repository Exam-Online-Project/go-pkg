package outbox

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEvent(t *testing.T) {
	tests := []struct {
		name          string
		aggregateID   string
		aggregateType string
		eventType     string
		data          any
		wantErr       bool
	}{
		{
			name:          "happy path - map payload",
			aggregateID:   "550e8400-e29b-41d4-a716-446655440000",
			aggregateType: "Question",
			eventType:     "qbank.question.created",
			data:          map[string]any{"id": "123", "title": "test"},
			wantErr:       false,
		},
		{
			name:          "happy path - struct payload",
			aggregateID:   "test-id",
			aggregateType: "User",
			eventType:     "user.user.created",
			data:          struct{ Name string }{Name: "test"},
			wantErr:       false,
		},
		{
			name:          "happy path - nil payload",
			aggregateID:   "test-id",
			aggregateType: "User",
			eventType:     "user.user.deleted",
			data:          nil,
			wantErr:       false,
		},
		{
			name:          "error - unmarshalable payload",
			aggregateID:   "test-id",
			aggregateType: "User",
			eventType:     "user.user.created",
			data:          make(chan int),
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, err := NewEvent(tt.aggregateID, tt.aggregateType, tt.eventType, tt.data)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, event)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, event)

			assert.NotEqual(t, [16]byte{}, event.ID)
			assert.Equal(t, tt.aggregateID, event.AggregateID)
			assert.Equal(t, tt.aggregateType, event.AggregateType)
			assert.Equal(t, tt.eventType, event.EventType)
			assert.NotEmpty(t, event.Payload)
			assert.Equal(t, StatusPending, event.Status)
			assert.Equal(t, 0, event.RetryCount)
			assert.Equal(t, 5, event.MaxRetries)
			assert.False(t, event.CreatedAt.IsZero())
			assert.Nil(t, event.PublishedAt)
			assert.Nil(t, event.LastError)
			assert.JSONEq(t, `{}`, string(event.Metadata))
		})
	}
}

func TestEvent_PartitionKey(t *testing.T) {
	tests := []struct {
		name          string
		aggregateType string
		aggregateID   string
		expected      string
	}{
		{"standard", "User", "user-123", "User:user-123"},
		{"uuid id", "Question", "550e8400-e29b-41d4-a716-446655440000", "Question:550e8400-e29b-41d4-a716-446655440000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := &Event{
				AggregateType: tt.aggregateType,
				AggregateID:   tt.aggregateID,
			}
			assert.Equal(t, tt.expected, event.PartitionKey())
		})
	}
}

func TestStatus_Constants(t *testing.T) {
	assert.Equal(t, Status("pending"), StatusPending)
	assert.Equal(t, Status("published"), StatusPublished)
	assert.Equal(t, Status("failed"), StatusFailed)
}
