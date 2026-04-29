package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	apperrors "github.com/gabrieldarezzo/ntd/src/errors"
	"github.com/gabrieldarezzo/ntd/src/dtos"
	"github.com/gabrieldarezzo/ntd/src/interfaces"
	"github.com/gabrieldarezzo/ntd/src/models"
)

// MessageServiceImpl is the concrete implementation of interfaces.MessageService.
// Single Responsibility: orchestrates the "send message" use-case.
// Dependency Inversion: all dependencies are injected as interfaces.
type MessageServiceImpl struct {
	messageRepo  interfaces.MessageRepository
	userRepo     interfaces.UserRepository
	categoryRepo interfaces.CategoryRepository
	notifSvc     *NotificationService
}

// NewMessageService creates a MessageServiceImpl with all dependencies injected.
func NewMessageService(
	messageRepo interfaces.MessageRepository,
	userRepo interfaces.UserRepository,
	categoryRepo interfaces.CategoryRepository,
	notifSvc *NotificationService,
) *MessageServiceImpl {
	return &MessageServiceImpl{
		messageRepo:  messageRepo,
		userRepo:     userRepo,
		categoryRepo: categoryRepo,
		notifSvc:     notifSvc,
	}
}

// SendMessage validates input, persists the message, then notifies all subscribed users.
//
// Steps:
//  1. Sanitize and validate that Body is non-empty (DTO-level validation).
//  2. Look up the category by name — returns an error if not found.
//  3. Persist the Message record.
//  4. Find all users subscribed to that category.
//  5. Notify each user through their configured channels.
func (s *MessageServiceImpl) SendMessage(ctx context.Context, dto dtos.SendMessageDTO) error {
	// Step 1: sanitize + validate input.
	dto.Sanitize()
	if validationErr := dto.Validate(); validationErr != "" {
		return fmt.Errorf("%w: %s", apperrors.ErrInvalidInput, validationErr)
	}

	// Step 2: find the category.
	category, err := s.categoryRepo.FindByName(ctx, dto.CategoryName)
	if err != nil {
		if errors.Is(err, apperrors.ErrCategoryNotFound) {
			return apperrors.ErrCategoryNotFound
		}
		return fmt.Errorf("failed to look up category: %w", err)
	}

	// Step 3: persist the message.
	message := &models.Message{
		CategoryID: category.ID,
		Body:       dto.Body,
	}
	if err := s.messageRepo.Create(ctx, message); err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}
	// Attach the preloaded category so notification channels can display it.
	message.Category = *category

	// Step 4: find all subscribers.
	users, err := s.userRepo.FindBySubscribedCategory(ctx, category.ID)
	if err != nil {
		return fmt.Errorf("failed to fetch subscribers: %w", err)
	}

	// Step 5: dispatch notifications (fault-tolerant — never returns an error from here).
	for _, user := range users {
		s.notifSvc.NotifyUser(ctx, user, *message)
	}

	slog.Info("message sent", "category", category.Name, "subscribers", len(users))
	return nil
}

// GetAllLogs delegates to the notification log repository and returns all logs.
func (s *MessageServiceImpl) GetAllLogs(ctx context.Context) ([]models.NotificationLog, error) {
	return s.notifSvc.logRepo.FindAll(ctx)
}

// GetLogsPaginated returns a paginated slice of logs and the total count.
func (s *MessageServiceImpl) GetLogsPaginated(ctx context.Context, limit, offset int) ([]models.NotificationLog, int64, error) {
	return s.notifSvc.logRepo.FindPaginated(ctx, limit, offset)
}
