package migrations

import (
	"log"

	"github.com/gabrieldarezzo/ntd/src/models"
	"gorm.io/gorm"
)

// Run executes GORM AutoMigrate for all application models.
// All schema changes should go through migrations — never manual DB edits.
func Run(db *gorm.DB) {
	log.Println("[Migrations] Running AutoMigrate...")

	err := db.AutoMigrate(
		&models.Category{},
		&models.User{},
		&models.Message{},
		&models.NotificationLog{},
	)
	if err != nil {
		log.Fatalf("[Migrations] AutoMigrate failed: %v", err)
	}

	log.Println("[Migrations] AutoMigrate completed successfully.")
}
