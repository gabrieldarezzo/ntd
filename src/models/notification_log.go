package models

import "time"

// NotificationLog records every notification attempt (sent or failed).
// Single Responsibility: holds only log/audit data.
type NotificationLog struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	MessageID    uint      `gorm:"not null;index" json:"message_id"`
	Message      Message   `gorm:"foreignKey:MessageID;constraint:OnDelete:CASCADE" json:"message"`
	UserID       uint      `gorm:"not null;index" json:"user_id"`
	User         User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user"`
	Channel      string    `gorm:"not null" json:"channel"`
	Status       string    `gorm:"not null" json:"status"`        // "sent" | "failed"
	ErrorMessage string    `gorm:"default:null" json:"error_message"`
	Attempts     int       `gorm:"not null;default:0" json:"attempts"`
	SentAt       time.Time `gorm:"autoCreateTime" json:"sent_at"`
}
