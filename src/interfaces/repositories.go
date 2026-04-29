package interfaces

import (
	"context"

	"github.com/gabrieldarezzo/ntd/src/models"
)

// CategoryRepository defines the data-access contract for categories.
// Dependency Inversion: services depend on this abstraction, not the concrete GORM implementation.
type CategoryRepository interface {
	FindAll(ctx context.Context) ([]models.Category, error)
	FindByName(ctx context.Context, name string) (*models.Category, error)
	FindByID(ctx context.Context, id uint) (*models.Category, error)
}

// UserRepository defines the data-access contract for users.
type UserRepository interface {
	FindAll(ctx context.Context) ([]models.User, error)
	FindByID(ctx context.Context, id uint) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindBySubscribedCategory(ctx context.Context, categoryID uint) ([]models.User, error)
	Create(ctx context.Context, user *models.User) error
	FirstOrCreate(ctx context.Context, user *models.User, conditions interface{}) error
}

// MessageRepository defines the data-access contract for messages.
type MessageRepository interface {
	Create(ctx context.Context, message *models.Message) error
	FindAll(ctx context.Context) ([]models.Message, error)
	FindByID(ctx context.Context, id uint) (*models.Message, error)
}

// NotificationLogRepository defines the data-access contract for notification logs.
type NotificationLogRepository interface {
	Create(ctx context.Context, log *models.NotificationLog) error
	FindAll(ctx context.Context) ([]models.NotificationLog, error)
	FindByUserID(ctx context.Context, userID uint) ([]models.NotificationLog, error)
	FindByMessageID(ctx context.Context, messageID uint) ([]models.NotificationLog, error)
	FindPaginated(ctx context.Context, limit, offset int) ([]models.NotificationLog, int64, error)
}
