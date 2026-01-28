package event

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrConsumerClosed = errors.New("consumer is closed")
)

// RedisConsumer implements Consumer interface using Redis Streams
type RedisConsumer struct {
	client        *redis.Client
	streamName    string
	groupName     string
	consumerName  string
	batchSize     int64
	blockDuration time.Duration
	handlers      map[EventType][]EventHandler
	globalHandler EventHandler
	closeChan     chan struct{}
	wg            sync.WaitGroup
	closed        bool
	mu            sync.RWMutex
}

// ConsumerConfig holds consumer configuration
type ConsumerConfig struct {
	StreamName    string
	GroupName     string
	ConsumerName  string
	BatchSize     int64
	BlockDuration time.Duration
}

// NewRedisConsumer creates a new Redis stream consumer
func NewRedisConsumer(client *redis.Client, cfg ConsumerConfig) (*RedisConsumer, error) {
	if cfg.StreamName == "" {
		cfg.StreamName = DefaultStreamName
	}
	if cfg.GroupName == "" {
		cfg.GroupName = "default-group"
	}
	if cfg.ConsumerName == "" {
		cfg.ConsumerName = "consumer-1"
	}
	if cfg.BatchSize == 0 {
		cfg.BatchSize = 10
	}
	if cfg.BlockDuration == 0 {
		cfg.BlockDuration = 5 * time.Second
	}

	c := &RedisConsumer{
		client:        client,
		streamName:    cfg.StreamName,
		groupName:     cfg.GroupName,
		consumerName:  cfg.ConsumerName,
		batchSize:     cfg.BatchSize,
		blockDuration: cfg.BlockDuration,
		handlers:      make(map[EventType][]EventHandler),
		closeChan:     make(chan struct{}),
	}

	// Create consumer group if not exists
	ctx := context.Background()
	err := c.client.XGroupCreateMkStream(ctx, c.streamName, c.groupName, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return nil, fmt.Errorf("failed to create consumer group: %w", err)
	}

	return c, nil
}

// On registers a handler for a specific event type
func (c *RedisConsumer) On(eventType EventType, handler EventHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[eventType] = append(c.handlers[eventType], handler)
}

// OnAll registers a global handler for all events
func (c *RedisConsumer) OnAll(handler EventHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.globalHandler = handler
}

// Subscribe starts consuming events
func (c *RedisConsumer) Subscribe(ctx context.Context, handler EventHandler) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrConsumerClosed
	}
	c.globalHandler = handler
	c.mu.Unlock()

	return c.Start(ctx)
}

// Start starts the consumer
func (c *RedisConsumer) Start(ctx context.Context) error {
	c.wg.Add(1)
	go c.consumeLoop(ctx)

	// Also process pending messages
	c.wg.Add(1)
	go c.processPending(ctx)

	return nil
}

// consumeLoop is the main consumption loop
func (c *RedisConsumer) consumeLoop(ctx context.Context) {
	defer c.wg.Done()

	for {
		select {
		case <-c.closeChan:
			return
		case <-ctx.Done():
			return
		default:
			c.readAndProcess(ctx, ">") // ">" means new messages
		}
	}
}

// processPending processes pending messages that weren't acknowledged
func (c *RedisConsumer) processPending(ctx context.Context) {
	defer c.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.closeChan:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.claimPendingMessages(ctx)
		}
	}
}

// readAndProcess reads messages from the stream and processes them
func (c *RedisConsumer) readAndProcess(ctx context.Context, startID string) {
	streams, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    c.groupName,
		Consumer: c.consumerName,
		Streams:  []string{c.streamName, startID},
		Count:    c.batchSize,
		Block:    c.blockDuration,
	}).Result()

	if err != nil {
		if err == redis.Nil {
			return // No messages
		}
		log.Printf("Error reading from stream: %v", err)
		time.Sleep(time.Second)
		return
	}

	for _, stream := range streams {
		for _, msg := range stream.Messages {
			c.processMessage(ctx, msg)
		}
	}
}

// processMessage processes a single message
func (c *RedisConsumer) processMessage(ctx context.Context, msg redis.XMessage) {
	event, err := FromMap(msg.Values)
	if err != nil {
		log.Printf("Failed to parse event: %v", err)
		// Acknowledge bad messages to prevent reprocessing
		c.client.XAck(ctx, c.streamName, c.groupName, msg.ID)
		return
	}

	// Call handlers
	if err := c.callHandlers(ctx, event); err != nil {
		log.Printf("Error handling event %s: %v", event.ID, err)
		// Don't acknowledge on error - message will be reprocessed
		return
	}

	// Acknowledge successful processing
	if err := c.client.XAck(ctx, c.streamName, c.groupName, msg.ID).Err(); err != nil {
		log.Printf("Failed to acknowledge message %s: %v", msg.ID, err)
	}
}

// callHandlers calls registered handlers for an event
func (c *RedisConsumer) callHandlers(ctx context.Context, event *Event) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Call global handler first
	if c.globalHandler != nil {
		if err := c.globalHandler(ctx, event); err != nil {
			return err
		}
	}

	// Call event-specific handlers
	handlers, ok := c.handlers[event.Type]
	if !ok {
		return nil
	}

	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}

	return nil
}

// claimPendingMessages claims old pending messages from dead consumers
func (c *RedisConsumer) claimPendingMessages(ctx context.Context) {
	pending, err := c.client.XPendingExt(ctx, &redis.XPendingExtArgs{
		Stream: c.streamName,
		Group:  c.groupName,
		Start:  "-",
		End:    "+",
		Count:  100,
	}).Result()

	if err != nil {
		log.Printf("Error getting pending messages: %v", err)
		return
	}

	// Claim messages that have been pending for more than 1 minute
	minIdleTime := time.Minute
	var ids []string
	for _, p := range pending {
		if p.Idle >= minIdleTime {
			ids = append(ids, p.ID)
		}
	}

	if len(ids) == 0 {
		return
	}

	messages, err := c.client.XClaim(ctx, &redis.XClaimArgs{
		Stream:   c.streamName,
		Group:    c.groupName,
		Consumer: c.consumerName,
		MinIdle:  minIdleTime,
		Messages: ids,
	}).Result()

	if err != nil {
		log.Printf("Error claiming messages: %v", err)
		return
	}

	for _, msg := range messages {
		c.processMessage(ctx, msg)
	}
}

// Close closes the consumer
func (c *RedisConsumer) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.mu.Unlock()

	close(c.closeChan)
	c.wg.Wait()
	return nil
}

// GetStreamInfo returns information about the stream
func (c *RedisConsumer) GetStreamInfo(ctx context.Context) (*redis.XInfoStream, error) {
	return c.client.XInfoStream(ctx, c.streamName).Result()
}

// GetPendingCount returns the number of pending messages
func (c *RedisConsumer) GetPendingCount(ctx context.Context) (int64, error) {
	info, err := c.client.XPending(ctx, c.streamName, c.groupName).Result()
	if err != nil {
		return 0, err
	}
	return info.Count, nil
}
