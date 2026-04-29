package repositories

import (
	"context"

	"github.com/gabrieldarezzo/ntd/src/models"
	"gorm.io/gorm"
)

// userRepository is the concrete GORM implementation of interfaces.UserRepository.
// Single Responsibility: handles all DB access for users.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository backed by the provided *gorm.DB.
func NewUserRepository(db *gorm.DB) *userRepository {
	return &userRepository{db: db}
}

// FindAll returns every user with their Subscriptions and Channels preloaded.
func (r *userRepository) FindAll(ctx context.Context) ([]models.User, error) {
	var users []models.User
	result := r.db.WithContext(ctx).Preload("Subscriptions").Find(&users)
	return users, result.Error
}

// FindByID looks up a user by primary key, preloading Subscriptions.
func (r *userRepository) FindByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	result := r.db.WithContext(ctx).Preload("Subscriptions").First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// FindByEmail looks up a user by email address.
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	result := r.db.WithContext(ctx).Preload("Subscriptions").Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// FindBySubscribedCategory returns all users subscribed to the given category, with Subscriptions preloaded.
// Uses a JOIN on the many2many join table to avoid N+1.
func (r *userRepository) FindBySubscribedCategory(ctx context.Context, categoryID uint) ([]models.User, error) {
	var users []models.User
	result := r.db.WithContext(ctx).
		Preload("Subscriptions").
		Joins("JOIN user_subscriptions ON user_subscriptions.user_id = users.id").
		Where("user_subscriptions.category_id = ?", categoryID).
		Find(&users)
	return users, result.Error
}

// Create persists a new user to the database.
func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// FirstOrCreate finds the first user matching conditions or creates it if not found.
// The user pointer is populated with the found/created record.
func (r *userRepository) FirstOrCreate(ctx context.Context, user *models.User, conditions interface{}) error {
	return r.db.WithContext(ctx).Where(conditions).FirstOrCreate(user).Error
}
