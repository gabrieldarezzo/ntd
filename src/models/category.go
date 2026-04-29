package models

// Category represents a message category (e.g. Sports, Finance, Movies).
// Single Responsibility: holds only category data.
type Category struct {
	ID   uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name string `gorm:"not null;uniqueIndex" json:"name"`
}
