package repositories

import (
	"context"

	"github.com/gabrieldarezzo/ntd/src/models"
	"gorm.io/gorm"
)

// messageRepository is the concrete GORM implementation of interfaces.MessageRepository.
// Single Responsibility: handles all DB access for messages.
type messageRepository struct {
	db *gorm.DB
}

// NewMessageRepository creates a new MessageRepository backed by the provided *gorm.DB.
func NewMessageRepository(db *gorm.DB) *messageRepository {
	return &messageRepository{db: db}
}

// Create persists a new message to the database.
func (r *messageRepository) Create(ctx context.Context, message *models.Message) error {
	return r.db.WithContext(ctx).Create(message).Error
}

// FindAll returns all messages with their Category preloaded.
func (r *messageRepository) FindAll(ctx context.Context) ([]models.Message, error) {
	var messages []models.Message
	result := r.db.WithContext(ctx).Preload("Category").Order("created_at DESC").Find(&messages)
	return messages, result.Error
}

// FindByID looks up a message by primary key, preloading Category.
func (r *messageRepository) FindByID(ctx context.Context, id uint) (*models.Message, error) {
	var message models.Message
	result := r.db.WithContext(ctx).Preload("Category").First(&message, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &message, nil
}
