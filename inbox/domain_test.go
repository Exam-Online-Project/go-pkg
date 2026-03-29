package inbox

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatus_Constants(t *testing.T) {
	assert.Equal(t, Status("received"), StatusReceived)
	assert.Equal(t, Status("dispatched"), StatusDispatched)
	assert.Equal(t, Status("completed"), StatusCompleted)
	assert.Equal(t, Status("failed"), StatusFailed)
}
