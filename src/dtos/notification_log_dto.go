package dtos

import "time"

// NotificationLogDTO is the outbound representation of a NotificationLog record.
// Decouples the API response shape from the internal model structure.
type NotificationLogDTO struct {
	ID           uint      `json:"id"`
	MessageID    uint      `json:"message_id"`
	MessageBody  string    `json:"message_body"`
	Category     string    `json:"category"`
	UserID       uint      `json:"user_id"`
	UserName     string    `json:"user_name"`
	Channel      string    `json:"channel"`
	Status       string    `json:"status"`
	ErrorMessage string    `json:"error_message,omitempty"`
	Attempts     int       `json:"attempts"`
	SentAt       time.Time `json:"sent_at"`
}
