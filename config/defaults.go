package config

import "time"

// DefaultOutboxConfig returns sensible defaults for outbox relay.
func DefaultOutboxConfig() OutboxConfig {
	return OutboxConfig{
		PollInterval: 1 * time.Second,
		BatchSize:    100,
		MaxRetries:   5,
	}
}

// DefaultInboxConfig returns sensible defaults for inbox processor.
func DefaultInboxConfig() InboxConfig {
	return InboxConfig{
		PollInterval: 1 * time.Second,
		BatchSize:    100,
		MaxRetries:   5,
	}
}
