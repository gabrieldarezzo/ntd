package models

import "time"

// Message represents a notification message belonging to a Category.
// Single Responsibility: holds only message data.
type Message struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CategoryID uint      `gorm:"not null;index" json:"category_id"`
	Category   Category  `gorm:"foreignKey:CategoryID;constraint:OnDelete:RESTRICT" json:"category"`
	Body       string    `gorm:"not null" json:"body"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}
