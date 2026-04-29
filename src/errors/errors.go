package apperrors

import "errors"

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidInput     = errors.New("invalid input")
	ErrMessageNotFound  = errors.New("message not found")
)
