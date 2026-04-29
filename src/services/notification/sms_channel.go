package notification

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gabrieldarezzo/ntd/src/models"
)

// SMSChannel implements the NotificationChannel interface for SMS delivery.
// Strategy Pattern: one concrete strategy for the SMS channel.
// Single Responsibility: only handles SMS notification logic.
type SMSChannel struct{}

// NewSMSChannel creates a new SMSChannel instance.
func NewSMSChannel() *SMSChannel {
	return &SMSChannel{}
}

// ChannelName returns the unique identifier for this channel.
func (s *SMSChannel) ChannelName() string {
	return "sms"
}

// Send simulates sending an SMS to the user's phone number.
// In production, replace this with a real SMS gateway call (e.g. Twilio).
func (s *SMSChannel) Send(ctx context.Context, user models.User, message models.Message) error {
	slog.Info("[SMS] Sending", "phone", user.Phone, "body", message.Body)
	// Mock: no real SMS is sent. Remove this comment and add real logic here.
	_ = fmt.Sprintf("sms:%s", user.Phone) // suppress unused import warning
	return nil
}
