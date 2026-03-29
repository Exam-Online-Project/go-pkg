package messaging

import (
	"context"
	"fmt"
	"sync"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/Exam-Online-Project/go-pkg/config"
	"github.com/Exam-Online-Project/go-pkg/logger"
)

// MessageHandler processes a single Kafka message.
type MessageHandler func(msg *sarama.ConsumerMessage) error

// Consumer wraps a Sarama ConsumerGroup.
type Consumer struct {
	cfg     config.KafkaConfig
	log     *logger.Logger
	group   sarama.ConsumerGroup
	handler MessageHandler
	topics  []string

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewConsumer creates a Kafka consumer group.
func NewConsumer(cfg config.KafkaConfig, handler MessageHandler, log *logger.Logger) (*Consumer, error) {
	sarCfg := sarama.NewConfig()
	sarCfg.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.NewBalanceStrategyRoundRobin()}
	sarCfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	if cfg.ClientID != "" {
		sarCfg.ClientID = cfg.ClientID
	}

	group, err := sarama.NewConsumerGroup(cfg.Brokers, cfg.GroupID, sarCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create consumer group: %w", err)
	}

	topics := cfg.ConsumerTopics
	if len(topics) == 0 && cfg.Topic != "" {
		topics = []string{cfg.Topic}
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Consumer{
		cfg:     cfg,
		log:     log,
		group:   group,
		handler: handler,
		topics:  topics,
		ctx:     ctx,
		cancel:  cancel,
	}, nil
}

// Start begins consuming messages in a background goroutine.
func (c *Consumer) Start() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		gh := &groupHandler{handler: c.handler, log: c.log}
		for {
			if err := c.group.Consume(c.ctx, c.topics, gh); err != nil {
				c.log.Error("consumer group error", zap.Error(err))
			}
			if c.ctx.Err() != nil {
				return
			}
		}
	}()
	c.log.Info("kafka consumer started",
		zap.Strings("topics", c.topics),
		zap.String("group", c.cfg.GroupID),
	)
}

// Stop signals the consumer to stop and waits for it to finish.
func (c *Consumer) Stop() error {
	c.cancel()
	c.wg.Wait()
	return c.group.Close()
}

// groupHandler implements sarama.ConsumerGroupHandler.
type groupHandler struct {
	handler MessageHandler
	log     *logger.Logger
}

func (g *groupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (g *groupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (g *groupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		if err := g.handler(msg); err != nil {
			g.log.Error("message handling failed",
				zap.String("topic", msg.Topic),
				zap.Int32("partition", msg.Partition),
				zap.Int64("offset", msg.Offset),
				zap.Error(err),
			)
			continue
		}
		session.MarkMessage(msg, "")
	}
	return nil
}
