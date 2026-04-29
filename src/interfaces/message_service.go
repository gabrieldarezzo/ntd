package interfaces

import (
	"context"

	"github.com/gabrieldarezzo/ntd/src/dtos"
	"github.com/gabrieldarezzo/ntd/src/models"
)

// MessageService defines the business-logic contract for message operations.
// Dependency Inversion: controllers depend on this abstraction, not the concrete implementation.
type MessageService interface {
	// SendMessage validates, persists, and dispatches a new message.
	SendMessage(ctx context.Context, dto dtos.SendMessageDTO) error

	// GetAllLogs returns all notification logs ordered by SentAt DESC with associations preloaded.
	GetAllLogs(ctx context.Context) ([]models.NotificationLog, error)

	// GetLogsPaginated returns a paginated slice of logs with total count.
	GetLogsPaginated(ctx context.Context, limit, offset int) ([]models.NotificationLog, int64, error)
}
