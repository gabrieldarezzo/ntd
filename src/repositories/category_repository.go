package repositories

import (
	"context"
	"errors"

	apperrors "github.com/gabrieldarezzo/ntd/src/errors"
	"github.com/gabrieldarezzo/ntd/src/models"
	"gorm.io/gorm"
)

// categoryRepository is the concrete GORM implementation of interfaces.CategoryRepository.
// Single Responsibility: handles all DB access for categories.
type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new CategoryRepository backed by the provided *gorm.DB.
func NewCategoryRepository(db *gorm.DB) *categoryRepository {
	return &categoryRepository{db: db}
}

// FindAll returns every category in the database.
func (r *categoryRepository) FindAll(ctx context.Context) ([]models.Category, error) {
	var categories []models.Category
	result := r.db.WithContext(ctx).Find(&categories)
	return categories, result.Error
}

// FindByName looks up a category by its exact name.
func (r *categoryRepository) FindByName(ctx context.Context, name string) (*models.Category, error) {
	var category models.Category
	result := r.db.WithContext(ctx).Where("name = ?", name).First(&category)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrCategoryNotFound
		}
		return nil, result.Error
	}
	return &category, nil
}

// FindByID looks up a category by its primary key.
func (r *categoryRepository) FindByID(ctx context.Context, id uint) (*models.Category, error) {
	var category models.Category
	result := r.db.WithContext(ctx).First(&category, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrCategoryNotFound
		}
		return nil, result.Error
	}
	return &category, nil
}
