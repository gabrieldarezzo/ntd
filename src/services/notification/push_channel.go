package notification

import (
	"context"
	"log/slog"

	"github.com/gabrieldarezzo/ntd/src/models"
)

// PushChannel implements the NotificationChannel interface for Push Notification delivery.
// Strategy Pattern: one concrete strategy for the Push channel.
// Single Responsibility: only handles push notification logic.
type PushChannel struct{}

// NewPushChannel creates a new PushChannel instance.
func NewPushChannel() *PushChannel {
	return &PushChannel{}
}

// ChannelName returns the unique identifier for this channel.
func (p *PushChannel) ChannelName() string {
	return "push"
}

// Send simulates sending a push notification to the user's device.
// In production, replace this with a real push provider call (e.g. FCM, APNs).
func (p *PushChannel) Send(ctx context.Context, user models.User, message models.Message) error {
	slog.Info("[Push] Sending push notification", "user_id", user.ID, "body", message.Body)
	// Mock: no real push is sent. Remove this comment and add real logic here.
	return nil
}
