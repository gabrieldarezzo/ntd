package interfaces

import (
	"context"

	"github.com/gabrieldarezzo/ntd/src/models"
)

// NotificationChannel defines the contract for any notification delivery channel.
// Open/Closed Principle: add new channels without modifying existing code.
// Interface Segregation: small, focused interface for channel behaviour only.
type NotificationChannel interface {
	// Send delivers the message to the user via this channel.
	Send(ctx context.Context, user models.User, message models.Message) error

	// ChannelName returns the unique identifier for this channel (e.g. "sms", "email", "push").
	ChannelName() string
}
