package event

import (
	"context"
	"log"
)

// ExampleHandlers contains example event handlers
type ExampleHandlers struct{}

// NewExampleHandlers creates new example handlers
func NewExampleHandlers() *ExampleHandlers {
	return &ExampleHandlers{}
}

// HandleUserCreated handles user created events
func (h *ExampleHandlers) HandleUserCreated(ctx context.Context, event *Event) error {
	var payload UserCreatedPayload
	if err := event.ParsePayload(&payload); err != nil {
		return err
	}

	log.Printf("User created: %s (%s) - %s", payload.Name, payload.Email, payload.UserID)

	// Add your logic here:
	// - Send welcome email
	// - Create default settings
	// - Notify admin
	// etc.

	return nil
}

// HandleUserLoggedIn handles user logged in events
func (h *ExampleHandlers) HandleUserLoggedIn(ctx context.Context, event *Event) error {
	var payload UserLoggedInPayload
	if err := event.ParsePayload(&payload); err != nil {
		return err
	}

	log.Printf("User logged in: %s from %s (device: %s)", 
		payload.UserID, payload.IPAddress, payload.DeviceName)

	// Add your logic here:
	// - Log login activity
	// - Check for suspicious login
	// - Update last login time
	// etc.

	return nil
}

// HandleFileUploaded handles file uploaded events
func (h *ExampleHandlers) HandleFileUploaded(ctx context.Context, event *Event) error {
	var payload FileUploadedPayload
	if err := event.ParsePayload(&payload); err != nil {
		return err
	}

	log.Printf("File uploaded: %s (%d bytes) by user %s", 
		payload.FileName, payload.FileSize, payload.UserID)

	// Add your logic here:
	// - Generate thumbnails for images
	// - Scan for viruses
	// - Index for search
	// etc.

	return nil
}

// HandleNotificationSend handles notification events
func (h *ExampleHandlers) HandleNotificationSend(ctx context.Context, event *Event) error {
	var payload NotificationPayload
	if err := event.ParsePayload(&payload); err != nil {
		return err
	}

	log.Printf("Sending notification to user %s: %s", payload.UserID, payload.Title)

	// Add your logic here:
	// - Send push notification
	// - Store in notification center
	// - Send WebSocket event
	// etc.

	return nil
}

// HandleEmailSend handles email events
func (h *ExampleHandlers) HandleEmailSend(ctx context.Context, event *Event) error {
	var payload EmailPayload
	if err := event.ParsePayload(&payload); err != nil {
		return err
	}

	log.Printf("Sending email to %v: %s", payload.To, payload.Subject)

	// Add your logic here:
	// - Send via SMTP
	// - Send via SendGrid/Mailgun/etc
	// - Log email activity
	// etc.

	return nil
}

// RegisterAll registers all example handlers with a consumer
func (h *ExampleHandlers) RegisterAll(consumer *RedisConsumer) {
	consumer.On(EventUserCreated, h.HandleUserCreated)
	consumer.On(EventUserLoggedIn, h.HandleUserLoggedIn)
	consumer.On(EventFileUploaded, h.HandleFileUploaded)
	consumer.On(EventNotificationSend, h.HandleNotificationSend)
	consumer.On(EventEmailSend, h.HandleEmailSend)
}

// RegisterWithRouter registers all handlers with an event router
func (h *ExampleHandlers) RegisterWithRouter(router *EventRouter) {
	router.Register(EventUserCreated, h.HandleUserCreated)
	router.Register(EventUserLoggedIn, h.HandleUserLoggedIn)
	router.Register(EventFileUploaded, h.HandleFileUploaded)
	router.Register(EventNotificationSend, h.HandleNotificationSend)
	router.Register(EventEmailSend, h.HandleEmailSend)
}
