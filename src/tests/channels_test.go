package tests

import (
	"context"
	"testing"

	"github.com/gabrieldarezzo/ntd/src/models"
	"github.com/gabrieldarezzo/ntd/src/services/notification"
)

// TestSMSChannel_Send verifies that SMSChannel.Send returns no error.
func TestSMSChannel_Send(t *testing.T) {
	ch := notification.NewSMSChannel()
	user := models.User{ID: 1, Name: "Alice", Phone: "+1-555-0101"}
	msg := models.Message{ID: 1, Body: "Test SMS"}

	if err := ch.Send(context.Background(), user, msg); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

// TestEmailChannel_Send verifies that EmailChannel.Send returns no error.
func TestEmailChannel_Send(t *testing.T) {
	ch := notification.NewEmailChannel()
	user := models.User{ID: 1, Name: "Alice", Email: "alice@example.com"}
	msg := models.Message{ID: 1, Body: "Test email"}

	if err := ch.Send(context.Background(), user, msg); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

// TestPushChannel_Send verifies that PushChannel.Send returns no error.
func TestPushChannel_Send(t *testing.T) {
	ch := notification.NewPushChannel()
	user := models.User{ID: 1, Name: "Alice"}
	msg := models.Message{ID: 1, Body: "Test push"}

	if err := ch.Send(context.Background(), user, msg); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

// TestSMSChannel_ChannelName verifies that SMSChannel returns "sms".
func TestSMSChannel_ChannelName(t *testing.T) {
	ch := notification.NewSMSChannel()
	if ch.ChannelName() != "sms" {
		t.Errorf("expected channel name 'sms', got %q", ch.ChannelName())
	}
}

// TestEmailChannel_ChannelName verifies that EmailChannel returns "email".
func TestEmailChannel_ChannelName(t *testing.T) {
	ch := notification.NewEmailChannel()
	if ch.ChannelName() != "email" {
		t.Errorf("expected channel name 'email', got %q", ch.ChannelName())
	}
}

// TestPushChannel_ChannelName verifies that PushChannel returns "push".
func TestPushChannel_ChannelName(t *testing.T) {
	ch := notification.NewPushChannel()
	if ch.ChannelName() != "push" {
		t.Errorf("expected channel name 'push', got %q", ch.ChannelName())
	}
}
