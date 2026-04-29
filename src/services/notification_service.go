package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/gabrieldarezzo/ntd/src/interfaces"
	"github.com/gabrieldarezzo/ntd/src/models"
	"github.com/gabrieldarezzo/ntd/src/services/notification"
)

const (
	maxRetryAttempts = 3
	baseBackoff      = 100 * time.Millisecond
)

// NotificationService orchestrates per-user notification dispatch and audit logging.
// Single Responsibility: only handles the "notify a user" use-case.
// Dependency Inversion: depends on the NotificationLogRepository interface, not a concrete type.
type NotificationService struct {
	logRepo    interfaces.NotificationLogRepository
	dispatcher *notification.NotificationDispatcher
}

// NewNotificationService creates a NotificationService with the given dependencies injected.
func NewNotificationService(
	logRepo interfaces.NotificationLogRepository,
	dispatcher *notification.NotificationDispatcher,
) *NotificationService {
	return &NotificationService{
		logRepo:    logRepo,
		dispatcher: dispatcher,
	}
}

// NotifyUser iterates over every channel the user has configured and dispatches the message.
// Each channel dispatch is retried up to maxRetryAttempts times with exponential backoff.
// Failures are never fatal: the error is logged to stdout and a "failed" log record is persisted.
// This satisfies the fault-tolerant dispatch requirement from CLAUDE.md.
func (s *NotificationService) NotifyUser(ctx context.Context, user models.User, message models.Message) {
	for _, channelName := range user.Channels {
		entry := &models.NotificationLog{
			MessageID: message.ID,
			UserID:    user.ID,
			Channel:   channelName,
			SentAt:    time.Now().UTC(),
		}

		var lastErr error
		var attempts int

		for attempt := 1; attempt <= maxRetryAttempts; attempt++ {
			attempts = attempt
			err := s.dispatcher.Dispatch(ctx, channelName, user, message)
			if err == nil {
				lastErr = nil
				break
			}
			lastErr = err
			slog.Warn("notification dispatch failed, will retry",
				"channel", channelName,
				"user_id", user.ID,
				"attempt", attempt,
				"max_attempts", maxRetryAttempts,
				"err", err,
			)
			// Sleep with exponential backoff, but skip sleep on last attempt.
			if attempt < maxRetryAttempts {
				backoff := baseBackoff * (1 << (attempt - 1))
				time.Sleep(backoff)
			}
		}

		entry.Attempts = attempts

		if lastErr != nil {
			// All attempts failed — log error without crashing (fault-tolerant dispatch).
			slog.Error("notification dispatch exhausted retries",
				"channel", channelName,
				"user_id", user.ID,
				"attempts", attempts,
				"err", lastErr,
			)
			entry.Status = "failed"
			entry.ErrorMessage = lastErr.Error()
		} else {
			entry.Status = "sent"
			if attempts > 1 {
				slog.Info("notification dispatch succeeded after retry",
					"channel", channelName,
					"user_id", user.ID,
					"attempts", attempts,
				)
			}
		}

		// Persist the audit log; if this also fails, log it and move on.
		if logErr := s.logRepo.Create(ctx, entry); logErr != nil {
			slog.Error("failed to persist notification log",
				"channel", channelName,
				"user_id", user.ID,
				"err", logErr,
			)
		}
	}
}
