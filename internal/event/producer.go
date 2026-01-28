package event

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/redis/go-redis/v9"
)

const (
	// DefaultStreamName is the default Redis stream name
	DefaultStreamName = "events"
	// DefaultMaxLen is the default maximum stream length
	DefaultMaxLen = 10000
)

// RedisProducer implements Producer interface using Redis Streams
type RedisProducer struct {
	client     *redis.Client
	streamName string
	maxLen     int64
	asyncChan  chan *Event
	wg         sync.WaitGroup
	closeChan  chan struct{}
	closed     bool
	mu         sync.Mutex
}

// ProducerConfig holds producer configuration
type ProducerConfig struct {
	StreamName     string
	MaxLen         int64
	AsyncBufferSize int
}

// NewRedisProducer creates a new Redis stream producer
func NewRedisProducer(client *redis.Client, cfg ProducerConfig) *RedisProducer {
	if cfg.StreamName == "" {
		cfg.StreamName = DefaultStreamName
	}
	if cfg.MaxLen == 0 {
		cfg.MaxLen = DefaultMaxLen
	}
	if cfg.AsyncBufferSize == 0 {
		cfg.AsyncBufferSize = 1000
	}

	p := &RedisProducer{
		client:     client,
		streamName: cfg.StreamName,
		maxLen:     cfg.MaxLen,
		asyncChan:  make(chan *Event, cfg.AsyncBufferSize),
		closeChan:  make(chan struct{}),
	}

	// Start async worker
	p.wg.Add(1)
	go p.asyncWorker()

	return p
}

// Publish publishes an event to the Redis stream synchronously
func (p *RedisProducer) Publish(ctx context.Context, event *Event) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return fmt.Errorf("producer is closed")
	}
	p.mu.Unlock()

	args := &redis.XAddArgs{
		Stream: p.streamName,
		MaxLen: p.maxLen,
		Approx: true,
		Values: event.ToMap(),
	}

	_, err := p.client.XAdd(ctx, args).Result()
	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	return nil
}

// PublishAsync publishes an event asynchronously
func (p *RedisProducer) PublishAsync(event *Event) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return fmt.Errorf("producer is closed")
	}
	p.mu.Unlock()

	select {
	case p.asyncChan <- event:
		return nil
	default:
		return fmt.Errorf("async buffer is full")
	}
}

// asyncWorker processes async events
func (p *RedisProducer) asyncWorker() {
	defer p.wg.Done()

	for {
		select {
		case event := <-p.asyncChan:
			if err := p.Publish(context.Background(), event); err != nil {
				log.Printf("Failed to publish async event: %v", err)
			}
		case <-p.closeChan:
			// Drain remaining events
			for {
				select {
				case event := <-p.asyncChan:
					if err := p.Publish(context.Background(), event); err != nil {
						log.Printf("Failed to publish async event during shutdown: %v", err)
					}
				default:
					return
				}
			}
		}
	}
}

// Close closes the producer
func (p *RedisProducer) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.mu.Unlock()

	close(p.closeChan)
	p.wg.Wait()
	return nil
}

// StreamName returns the stream name
func (p *RedisProducer) StreamName() string {
	return p.streamName
}

// PublishBatch publishes multiple events in a pipeline
func (p *RedisProducer) PublishBatch(ctx context.Context, events []*Event) error {
	if len(events) == 0 {
		return nil
	}

	pipe := p.client.Pipeline()

	for _, event := range events {
		pipe.XAdd(ctx, &redis.XAddArgs{
			Stream: p.streamName,
			MaxLen: p.maxLen,
			Approx: true,
			Values: event.ToMap(),
		})
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to publish batch: %w", err)
	}

	return nil
}
