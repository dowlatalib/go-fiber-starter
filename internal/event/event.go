package event

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// EventType represents the type of event
type EventType string

const (
	// User events
	EventUserCreated         EventType = "user.created"
	EventUserUpdated         EventType = "user.updated"
	EventUserDeleted         EventType = "user.deleted"
	EventUserLoggedIn        EventType = "user.logged_in"
	EventUserLoggedOut       EventType = "user.logged_out"

	// File events
	EventFileUploaded        EventType = "file.uploaded"
	EventFileDeleted         EventType = "file.deleted"

	// Custom events
	EventNotificationSend    EventType = "notification.send"
	EventEmailSend           EventType = "email.send"
)

// Event represents a domain event
type Event struct {
	ID        string          `json:"id"`
	Type      EventType       `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	Metadata  Metadata        `json:"metadata"`
	CreatedAt time.Time       `json:"created_at"`
}

// Metadata contains event metadata
type Metadata struct {
	UserID        string `json:"user_id,omitempty"`
	CorrelationID string `json:"correlation_id,omitempty"`
	Source        string `json:"source,omitempty"`
	Version       string `json:"version,omitempty"`
}

// NewEvent creates a new event
func NewEvent(eventType EventType, payload interface{}, metadata Metadata) (*Event, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return &Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Payload:   payloadBytes,
		Metadata:  metadata,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// ParsePayload parses the event payload into the given type
func (e *Event) ParsePayload(v interface{}) error {
	return json.Unmarshal(e.Payload, v)
}

// ToMap converts the event to a map for Redis Stream
func (e *Event) ToMap() map[string]interface{} {
	metadataBytes, _ := json.Marshal(e.Metadata)
	return map[string]interface{}{
		"id":         e.ID,
		"type":       string(e.Type),
		"payload":    string(e.Payload),
		"metadata":   string(metadataBytes),
		"created_at": e.CreatedAt.Format(time.RFC3339Nano),
	}
}

// FromMap creates an event from a Redis Stream map
func FromMap(data map[string]interface{}) (*Event, error) {
	event := &Event{}

	if id, ok := data["id"].(string); ok {
		event.ID = id
	}

	if eventType, ok := data["type"].(string); ok {
		event.Type = EventType(eventType)
	}

	if payload, ok := data["payload"].(string); ok {
		event.Payload = json.RawMessage(payload)
	}

	if metadata, ok := data["metadata"].(string); ok {
		if err := json.Unmarshal([]byte(metadata), &event.Metadata); err != nil {
			return nil, err
		}
	}

	if createdAt, ok := data["created_at"].(string); ok {
		t, err := time.Parse(time.RFC3339Nano, createdAt)
		if err == nil {
			event.CreatedAt = t
		}
	}

	return event, nil
}

// Producer interface for publishing events
type Producer interface {
	Publish(ctx context.Context, event *Event) error
	PublishAsync(event *Event) error
	Close() error
}

// Consumer interface for consuming events
type Consumer interface {
	Subscribe(ctx context.Context, handler EventHandler) error
	Close() error
}

// EventHandler is a function that handles events
type EventHandler func(ctx context.Context, event *Event) error

// EventHandlerFunc wraps a function to implement EventHandler
type EventHandlerFunc func(ctx context.Context, event *Event) error

// Common payload types

// UserCreatedPayload represents user creation event data
type UserCreatedPayload struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

// UserLoggedInPayload represents user login event data
type UserLoggedInPayload struct {
	UserID     string `json:"user_id"`
	DeviceName string `json:"device_name"`
	IPAddress  string `json:"ip_address"`
}

// FileUploadedPayload represents file upload event data
type FileUploadedPayload struct {
	FileID      string `json:"file_id"`
	FileName    string `json:"file_name"`
	FileSize    int64  `json:"file_size"`
	ContentType string `json:"content_type"`
	BucketName  string `json:"bucket_name"`
	ObjectName  string `json:"object_name"`
	UserID      string `json:"user_id"`
}

// NotificationPayload represents notification event data
type NotificationPayload struct {
	UserID  string                 `json:"user_id"`
	Title   string                 `json:"title"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// EmailPayload represents email event data
type EmailPayload struct {
	To      []string               `json:"to"`
	Subject string                 `json:"subject"`
	Body    string                 `json:"body"`
	Data    map[string]interface{} `json:"data,omitempty"`
}
