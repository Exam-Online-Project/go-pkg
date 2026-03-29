package messaging

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEventEnvelope(t *testing.T) {
	data := map[string]string{"key": "value"}

	env, err := NewEventEnvelope("test.event", data)
	require.NoError(t, err)
	require.NotNil(t, env)

	assert.Equal(t, "test.event", env.Type)
	assert.NotEmpty(t, env.Timestamp)

	// Verify Data is valid JSON containing our payload.
	var parsed map[string]string
	err = json.Unmarshal(env.Data, &parsed)
	require.NoError(t, err)
	assert.Equal(t, "value", parsed["key"])
}

func TestNewEventEnvelope_UnmarshalableData(t *testing.T) {
	env, err := NewEventEnvelope("test.event", make(chan int))
	assert.Error(t, err)
	assert.Nil(t, env)
}

func TestEventEnvelope_JSONRoundTrip(t *testing.T) {
	env, err := NewEventEnvelope("user.created", map[string]string{"id": "123"})
	require.NoError(t, err)

	data, err := json.Marshal(env)
	require.NoError(t, err)

	var parsed EventEnvelope
	err = json.Unmarshal(data, &parsed)
	require.NoError(t, err)

	assert.Equal(t, env.Type, parsed.Type)
	assert.Equal(t, env.Timestamp, parsed.Timestamp)
	assert.JSONEq(t, string(env.Data), string(parsed.Data))
}
