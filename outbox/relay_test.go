package outbox

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBackoffDuration(t *testing.T) {
	tests := []struct {
		step     int
		expected time.Duration
	}{
		{1, 1 * time.Second},
		{2, 2 * time.Second},
		{3, 4 * time.Second},
		{4, 8 * time.Second},
		{5, 16 * time.Second},
		{6, 32 * time.Second},
		{7, 60 * time.Second}, // capped at 60s
		{10, 60 * time.Second},
	}

	for _, tt := range tests {
		d := backoffDuration(tt.step)
		assert.Equal(t, tt.expected, d, "step=%d", tt.step)
	}
}
