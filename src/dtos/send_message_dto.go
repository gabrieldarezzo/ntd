package dtos

import "strings"

// MaxBodyLength is the maximum allowed length for a message body.
const MaxBodyLength = 1000

// SendMessageDTO carries validated input data for the SendMessage use-case.
// Used to decouple the HTTP layer from the service layer.
type SendMessageDTO struct {
	// CategoryName is the human-readable category name (e.g. "Sports").
	CategoryName string `json:"category_name"`

	// Body is the text content of the message. Must not be empty.
	Body string `json:"body"`
}

// Sanitize trims whitespace from Body in-place. Call before Validate.
func (d *SendMessageDTO) Sanitize() {
	d.Body = strings.TrimSpace(d.Body)
}

// Validate performs basic input validation on the DTO.
// Returns an error string; empty string means valid.
func (d *SendMessageDTO) Validate() string {
	d.Body = strings.TrimSpace(d.Body)
	if d.Body == "" {
		return "message body cannot be empty"
	}
	if len(d.Body) > MaxBodyLength {
		return "message body exceeds maximum length of 1000 characters"
	}
	if d.CategoryName == "" {
		return "category name cannot be empty"
	}
	return ""
}
