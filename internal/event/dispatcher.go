package event

import (
	"context"
	"fmt"
	"log"
	"sync"
)

// Dispatcher coordinates event publishing
type Dispatcher struct {
	producer Producer
	mu       sync.RWMutex
}

// NewDispatcher creates a new event dispatcher
func NewDispatcher(producer Producer) *Dispatcher {
	return &Dispatcher{
		producer: producer,
	}
}

// Dispatch publishes an event synchronously
func (d *Dispatcher) Dispatch(ctx context.Context, eventType EventType, payload interface{}, metadata Metadata) error {
	event, err := NewEvent(eventType, payload, metadata)
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return d.producer.Publish(ctx, event)
}

// DispatchAsync publishes an event asynchronously
func (d *Dispatcher) DispatchAsync(eventType EventType, payload interface{}, metadata Metadata) error {
	event, err := NewEvent(eventType, payload, metadata)
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return d.producer.PublishAsync(event)
}

// DispatchUserCreated dispatches a user created event
func (d *Dispatcher) DispatchUserCreated(ctx context.Context, userID, name, email string) error {
	return d.Dispatch(ctx, EventUserCreated, UserCreatedPayload{
		UserID: userID,
		Name:   name,
		Email:  email,
	}, Metadata{
		UserID: userID,
		Source: "auth-service",
	})
}

// DispatchUserLoggedIn dispatches a user logged in event
func (d *Dispatcher) DispatchUserLoggedIn(ctx context.Context, userID, deviceName, ipAddress string) error {
	return d.Dispatch(ctx, EventUserLoggedIn, UserLoggedInPayload{
		UserID:     userID,
		DeviceName: deviceName,
		IPAddress:  ipAddress,
	}, Metadata{
		UserID: userID,
		Source: "auth-service",
	})
}

// DispatchFileUploaded dispatches a file uploaded event
func (d *Dispatcher) DispatchFileUploaded(ctx context.Context, payload FileUploadedPayload) error {
	return d.Dispatch(ctx, EventFileUploaded, payload, Metadata{
		UserID: payload.UserID,
		Source: "storage-service",
	})
}

// DispatchNotification dispatches a notification event
func (d *Dispatcher) DispatchNotification(ctx context.Context, userID, title, message string, data map[string]interface{}) error {
	return d.Dispatch(ctx, EventNotificationSend, NotificationPayload{
		UserID:  userID,
		Title:   title,
		Message: message,
		Data:    data,
	}, Metadata{
		UserID: userID,
		Source: "notification-service",
	})
}

// DispatchEmail dispatches an email event
func (d *Dispatcher) DispatchEmail(ctx context.Context, to []string, subject, body string, data map[string]interface{}) error {
	return d.Dispatch(ctx, EventEmailSend, EmailPayload{
		To:      to,
		Subject: subject,
		Body:    body,
		Data:    data,
	}, Metadata{
		Source: "email-service",
	})
}

// Close closes the dispatcher
func (d *Dispatcher) Close() error {
	return d.producer.Close()
}

// EventRouter routes events to handlers based on type
type EventRouter struct {
	handlers map[EventType][]EventHandler
	mu       sync.RWMutex
}

// NewEventRouter creates a new event router
func NewEventRouter() *EventRouter {
	return &EventRouter{
		handlers: make(map[EventType][]EventHandler),
	}
}

// Register registers a handler for an event type
func (r *EventRouter) Register(eventType EventType, handler EventHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[eventType] = append(r.handlers[eventType], handler)
}

// Handle routes an event to registered handlers
func (r *EventRouter) Handle(ctx context.Context, event *Event) error {
	r.mu.RLock()
	handlers, ok := r.handlers[event.Type]
	r.mu.RUnlock()

	if !ok {
		log.Printf("No handlers registered for event type: %s", event.Type)
		return nil
	}

	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}

	return nil
}

// HandlerFunc returns the router as an EventHandler
func (r *EventRouter) HandlerFunc() EventHandler {
	return r.Handle
}
