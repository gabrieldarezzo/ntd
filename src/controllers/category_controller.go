package controllers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/gabrieldarezzo/ntd/src/dtos"
	"github.com/gabrieldarezzo/ntd/src/interfaces"
	"github.com/gabrieldarezzo/ntd/src/models"
)

// CategoryController handles HTTP requests for category listing.
// Single Responsibility: only exposes the categories resource via JSON.
// Dependency Inversion: depends on the CategoryRepository interface.
type CategoryController struct {
	categoryRepo interfaces.CategoryRepository
}

func NewCategoryController(categoryRepo interfaces.CategoryRepository) *CategoryController {
	return &CategoryController{categoryRepo: categoryRepo}
}

func (c *CategoryController) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := c.categoryRepo.FindAll(r.Context())
	if err != nil {
		slog.Error("failed to fetch categories", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	dtoList := toCategoryDTOs(categories)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dtoList); err != nil {
		slog.Error("JSON encode error for categories", "err", err)
	}
}

// toCategoryDTOs maps a slice of Category models to CategoryDTOs.
func toCategoryDTOs(categories []models.Category) []dtos.CategoryDTO {
	result := make([]dtos.CategoryDTO, 0, len(categories))
	for _, c := range categories {
		result = append(result, dtos.CategoryDTO{
			ID:   c.ID,
			Name: c.Name,
		})
	}
	return result
}
