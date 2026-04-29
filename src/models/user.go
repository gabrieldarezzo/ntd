package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// StringSlice is a custom type that serializes []string as JSON for GORM/Postgres TEXT column.
// Using JSON serialization avoids a dependency on lib/pq while remaining portable.
type StringSlice []string

// Scan implements the sql.Scanner interface — deserializes JSON from DB.
func (s *StringSlice) Scan(value interface{}) error {
	if value == nil {
		*s = StringSlice{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan type %T into StringSlice", value)
	}
	return json.Unmarshal(bytes, s)
}

// Value implements the driver.Valuer interface — serializes to JSON for DB storage.
func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// User represents a system user with notification preferences.
// Single Responsibility: holds only user data and associations.
type User struct {
	ID            uint          `gorm:"primaryKey;autoIncrement" json:"id"`
	Name          string        `gorm:"not null" json:"name"`
	Email         string        `gorm:"not null;uniqueIndex" json:"email"`
	Phone         string        `gorm:"not null" json:"phone"`
	Subscriptions []Category    `gorm:"many2many:user_subscriptions;" json:"subscriptions"`
	Channels      StringSlice   `gorm:"type:text;not null" json:"channels"`
}
