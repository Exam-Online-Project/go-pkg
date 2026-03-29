package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name  string
		level string
	}{
		{"debug level", "debug"},
		{"info level", "info"},
		{"warn level", "warn"},
		{"error level", "error"},
		{"unknown defaults to info", "unknown"},
		{"empty defaults to info", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := NewLogger(tt.level)
			require.NotNil(t, log)
			assert.NotNil(t, log.Logger)
		})
	}
}

func TestLogger_With(t *testing.T) {
	log := NewLogger("info")
	child := log.With(zap.String("service", "test"))
	require.NotNil(t, child)
}

func TestLogger_Methods(t *testing.T) {
	// Verify logging methods don't panic.
	log := NewLogger("debug")

	assert.NotPanics(t, func() { log.Info("info message", zap.String("k", "v")) })
	assert.NotPanics(t, func() { log.Debug("debug message") })
	assert.NotPanics(t, func() { log.Warn("warn message") })
	assert.NotPanics(t, func() { log.Error("error message") })
}
