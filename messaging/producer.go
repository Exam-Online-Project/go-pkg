package messaging

import (
	"fmt"
	"sync"
	"time"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/Exam-Online-Project/go-pkg/config"
	"github.com/Exam-Online-Project/go-pkg/logger"
)

// Producer wraps a Sarama SyncProducer with connection management.
type Producer struct {
	mu       sync.Mutex
	cfg      config.KafkaConfig
	log      *logger.Logger
	producer sarama.SyncProducer
	closed   bool
}

// NewProducer creates a producer that eagerly connects to Kafka brokers.
func NewProducer(cfg config.KafkaConfig, log *logger.Logger) (*Producer, error) {
	p := &Producer{cfg: cfg, log: log}
	if err := p.connect(); err != nil {
		return nil, err
	}
	return p, nil
}

// NewLazyProducer returns a producer whose connection is deferred until first use.
func NewLazyProducer(cfg config.KafkaConfig, log *logger.Logger) *Producer {
	return &Producer{cfg: cfg, log: log}
}

// Publish serialises value to JSON and sends it to the configured topic.
func (p *Producer) Publish(key string, value any) error {
	data, err := marshalJSON(value)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	return p.PublishRaw(key, data)
}

// PublishRaw sends a raw payload to the configured Kafka topic.
// Optional headers are attached to the Kafka message.
func (p *Producer) PublishRaw(key string, payload []byte, headers ...sarama.RecordHeader) error {
	if err := p.ensureConnected(); err != nil {
		return err
	}

	msg := &sarama.ProducerMessage{
		Topic:   p.cfg.Topic,
		Key:     sarama.StringEncoder(key),
		Value:   sarama.ByteEncoder(payload),
		Headers: headers,
	}

	partition, offset, err := p.producer.SendMessage(msg)
	if err != nil {
		p.log.Error("failed to send message",
			zap.String("topic", p.cfg.Topic),
			zap.Error(err),
		)
		p.reconnect()
		return fmt.Errorf("failed to send message: %w", err)
	}

	p.log.Debug("message sent",
		zap.String("topic", p.cfg.Topic),
		zap.String("key", key),
		zap.Int32("partition", partition),
		zap.Int64("offset", offset),
	)
	return nil
}

// Close shuts down the producer connection.
func (p *Producer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.closed = true
	if p.producer != nil {
		return p.producer.Close()
	}
	return nil
}

func (p *Producer) connect() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	cfg := newSaramaConfig(p.cfg)
	producer, err := sarama.NewSyncProducer(p.cfg.Brokers, cfg)
	if err != nil {
		return fmt.Errorf("failed to create kafka producer: %w", err)
	}
	p.producer = producer
	return nil
}

func (p *Producer) ensureConnected() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return fmt.Errorf("producer is closed")
	}
	if p.producer != nil {
		return nil
	}

	cfg := newSaramaConfig(p.cfg)
	producer, err := sarama.NewSyncProducer(p.cfg.Brokers, cfg)
	if err != nil {
		return fmt.Errorf("failed to create kafka producer: %w", err)
	}
	p.producer = producer
	return nil
}

func (p *Producer) reconnect() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.producer != nil {
		_ = p.producer.Close()
		p.producer = nil
	}
}

func newSaramaConfig(cfg config.KafkaConfig) *sarama.Config {
	c := sarama.NewConfig()
	c.Producer.RequiredAcks = sarama.WaitForAll
	c.Producer.Retry.Max = 3
	c.Producer.Retry.Backoff = 100 * time.Millisecond
	c.Producer.Return.Successes = true
	if cfg.ClientID != "" {
		c.ClientID = cfg.ClientID
	}
	return c
}
