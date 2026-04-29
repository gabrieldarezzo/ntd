package tests

import (
	"context"
	"testing"

	"github.com/gabrieldarezzo/ntd/src/models"
	"github.com/gabrieldarezzo/ntd/src/services/notification"
)

// TestDispatcher_KnownChannels verifies that all three built-in channels dispatch without error.
func TestDispatcher_KnownChannels(t *testing.T) {
	d := notification.NewNotificationDispatcher()

	user := models.User{ID: 1, Name: "Alice", Email: "alice@example.com", Phone: "+1-555-0101"}
	msg := models.Message{ID: 1, Body: "Test message", CategoryID: 1}

	for _, ch := range []string{"sms", "email", "push"} {
		if err := d.Dispatch(context.Background(), ch, user, msg); err != nil {
			t.Errorf("channel %q: unexpected error: %v", ch, err)
		}
	}
}

// TestDispatcher_UnknownChannel verifies that dispatching to an unregistered channel returns an error.
func TestDispatcher_UnknownChannel(t *testing.T) {
	d := notification.NewNotificationDispatcher()

	user := models.User{ID: 1}
	msg := models.Message{ID: 1, Body: "Test"}

	err := d.Dispatch(context.Background(), "fax", user, msg)
	if err == nil {
		t.Fatal("expected error for unknown channel 'fax', got nil")
	}
}

// TestDispatcher_Register verifies that a newly registered channel is dispatched correctly.
func TestDispatcher_Register(t *testing.T) {
	d := notification.NewNotificationDispatcher()

	// Use an existing SMS channel re-registered under a custom name.
	d.Register(&customTestChannel{name: "custom"})

	user := models.User{ID: 1}
	msg := models.Message{ID: 1, Body: "Custom test"}

	if err := d.Dispatch(context.Background(), "custom", user, msg); err != nil {
		t.Errorf("expected no error for custom channel, got: %v", err)
	}
}

// TestDispatcher_ChannelNames verifies ChannelName() returns the expected value for each channel.
func TestDispatcher_ChannelNames(t *testing.T) {
	tests := []struct {
		channel  interface{ ChannelName() string }
		expected string
	}{
		{notification.NewSMSChannel(), "sms"},
		{notification.NewEmailChannel(), "email"},
		{notification.NewPushChannel(), "push"},
	}

	for _, tc := range tests {
		if tc.channel.ChannelName() != tc.expected {
			t.Errorf("expected channel name %q, got %q", tc.expected, tc.channel.ChannelName())
		}
	}
}

// customTestChannel is a minimal NotificationChannel for testing dispatcher.Register.
type customTestChannel struct {
	name    string
	sendErr error
}

func (c *customTestChannel) ChannelName() string { return c.name }
func (c *customTestChannel) Send(_ context.Context, _ models.User, _ models.Message) error {
	return c.sendErr
}
