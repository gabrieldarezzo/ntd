package notification

import (
	"context"
	"fmt"

	"github.com/gabrieldarezzo/ntd/src/interfaces"
	"github.com/gabrieldarezzo/ntd/src/models"
)

// NotificationDispatcher selects and invokes the correct channel at runtime.
//
// Design Pattern — Strategy:
//
//	The dispatcher holds a registry of NotificationChannel implementations.
//	At runtime it looks up the appropriate strategy by channel name and delegates
//	the Send call to it. Adding a new channel requires only registering it here —
//	no existing code changes (Open/Closed Principle).
type NotificationDispatcher struct {
	channels map[string]interfaces.NotificationChannel
}

// NewNotificationDispatcher creates a dispatcher pre-loaded with all built-in channels.
func NewNotificationDispatcher() *NotificationDispatcher {
	d := &NotificationDispatcher{
		channels: make(map[string]interfaces.NotificationChannel),
	}
	d.Register(NewSMSChannel())
	d.Register(NewEmailChannel())
	d.Register(NewPushChannel())
	return d
}

// Register adds (or replaces) a channel strategy in the dispatcher.
func (d *NotificationDispatcher) Register(ch interfaces.NotificationChannel) {
	d.channels[ch.ChannelName()] = ch
}

// Dispatch looks up the channel by name and calls Send.
// Returns an error if the channel is not registered or if Send fails.
func (d *NotificationDispatcher) Dispatch(ctx context.Context, channelName string, user models.User, msg models.Message) error {
	ch, ok := d.channels[channelName]
	if !ok {
		return fmt.Errorf("unknown notification channel: %q", channelName)
	}
	return ch.Send(ctx, user, msg)
}
