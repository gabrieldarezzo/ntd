package repositories

import (
	"context"

	"github.com/gabrieldarezzo/ntd/src/models"
	"gorm.io/gorm"
)

// notificationLogRepository is the concrete GORM implementation of interfaces.NotificationLogRepository.
// Single Responsibility: handles all DB access for notification logs.
type notificationLogRepository struct {
	db *gorm.DB
}

// NewNotificationLogRepository creates a new NotificationLogRepository backed by the provided *gorm.DB.
func NewNotificationLogRepository(db *gorm.DB) *notificationLogRepository {
	return &notificationLogRepository{db: db}
}

// Create persists a new notification log entry.
func (r *notificationLogRepository) Create(ctx context.Context, log *models.NotificationLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

// FindAll returns all logs ordered by SentAt DESC, with Message (and its Category) and User preloaded.
func (r *notificationLogRepository) FindAll(ctx context.Context) ([]models.NotificationLog, error) {
	var logs []models.NotificationLog
	result := r.db.WithContext(ctx).
		Preload("Message.Category").
		Preload("User").
		Order("sent_at DESC").
		Find(&logs)
	return logs, result.Error
}

// FindByUserID returns all logs for a specific user, newest first.
func (r *notificationLogRepository) FindByUserID(ctx context.Context, userID uint) ([]models.NotificationLog, error) {
	var logs []models.NotificationLog
	result := r.db.WithContext(ctx).
		Preload("Message.Category").
		Preload("User").
		Where("user_id = ?", userID).
		Order("sent_at DESC").
		Find(&logs)
	return logs, result.Error
}

// FindByMessageID returns all logs for a specific message, newest first.
func (r *notificationLogRepository) FindByMessageID(ctx context.Context, messageID uint) ([]models.NotificationLog, error) {
	var logs []models.NotificationLog
	result := r.db.WithContext(ctx).
		Preload("Message.Category").
		Preload("User").
		Where("message_id = ?", messageID).
		Order("sent_at DESC").
		Find(&logs)
	return logs, result.Error
}

// FindPaginated returns a paginated slice of logs and the total count.
func (r *notificationLogRepository) FindPaginated(ctx context.Context, limit, offset int) ([]models.NotificationLog, int64, error) {
	var total int64
	var logs []models.NotificationLog

	baseQuery := r.db.WithContext(ctx).Model(&models.NotificationLog{})
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	result := r.db.WithContext(ctx).
		Preload("Message.Category").
		Preload("User").
		Order("sent_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs)
	return logs, total, result.Error
}
