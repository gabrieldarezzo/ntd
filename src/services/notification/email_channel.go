package notification

import (
	"context"
	"log/slog"

	"github.com/gabrieldarezzo/ntd/src/models"
)

// EmailChannel implements the NotificationChannel interface for Email delivery.
// Strategy Pattern: one concrete strategy for the Email channel.
// Single Responsibility: only handles email notification logic.
type EmailChannel struct{}

// NewEmailChannel creates a new EmailChannel instance.
func NewEmailChannel() *EmailChannel {
	return &EmailChannel{}
}

// ChannelName returns the unique identifier for this channel.
func (e *EmailChannel) ChannelName() string {
	return "email"
}

// Send simulates sending an email to the user's email address.
// In production, replace this with a real email provider call (e.g. SendGrid, SES).
func (e *EmailChannel) Send(ctx context.Context, user models.User, message models.Message) error {
	slog.Info("[Email] Sending", "email", user.Email, "body", message.Body)
	// Mock: no real email is sent. Remove this comment and add real logic here.
	return nil
}
