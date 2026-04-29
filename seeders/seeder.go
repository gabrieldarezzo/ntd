package seeders

import (
	"log"

	"github.com/gabrieldarezzo/ntd/src/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Run seeds all reference data (categories and mock users) idempotently.
// Safe to run multiple times — uses upsert / FirstOrCreate to avoid duplicates.
func Run(db *gorm.DB) {
	log.Println("[Seeder] Seeding reference data...")

	categories := seedCategories(db)
	seedUsers(db, categories)

	log.Println("[Seeder] Seeding completed.")
}

// seedCategories inserts the three canonical categories and returns them by name.
func seedCategories(db *gorm.DB) map[string]models.Category {
	names := []string{"Sports", "Finance", "Movies"}
	result := make(map[string]models.Category, len(names))

	for _, name := range names {
		cat := models.Category{Name: name}
		// ON CONFLICT DO NOTHING — idempotent upsert.
		db.Clauses(clause.OnConflict{DoNothing: true}).Create(&cat)

		// Re-fetch to get the ID regardless of whether it was just inserted or already existed.
		if err := db.Where("name = ?", name).First(&cat).Error; err != nil {
			log.Fatalf("[Seeder] Failed to fetch category %q: %v", name, err)
		}
		result[name] = cat
		log.Printf("[Seeder] Category ready: %s (ID=%d)", cat.Name, cat.ID)
	}

	return result
}

// seedUsers inserts the three mock users and assigns their subscriptions / channels.
func seedUsers(db *gorm.DB, cats map[string]models.Category) {
	type userSeed struct {
		Name          string
		Email         string
		Phone         string
		Subscriptions []models.Category
		Channels      models.StringSlice
	}

	seeds := []userSeed{
		{
			Name:          "Alice Johnson",
			Email:         "alice@example.com",
			Phone:         "+1-555-0101",
			Subscriptions: []models.Category{cats["Sports"], cats["Finance"]},
			Channels:      models.StringSlice{"email", "sms"},
		},
		{
			Name:          "Bob Smith",
			Email:         "bob@example.com",
			Phone:         "+1-555-0202",
			Subscriptions: []models.Category{cats["Movies"], cats["Sports"]},
			Channels:      models.StringSlice{"push", "email"},
		},
		{
			Name:          "Carol Davis",
			Email:         "carol@example.com",
			Phone:         "+1-555-0303",
			Subscriptions: []models.Category{cats["Finance"], cats["Movies"]},
			Channels:      models.StringSlice{"sms", "push"},
		},
	}

	for _, s := range seeds {
		var user models.User
		// Find or create by email (unique key).
		if err := db.Where(models.User{Email: s.Email}).FirstOrCreate(&user, models.User{
			Name:     s.Name,
			Email:    s.Email,
			Phone:    s.Phone,
			Channels: s.Channels,
		}).Error; err != nil {
			log.Printf("[Seeder] Failed to upsert user %q: %v", s.Email, err)
			continue
		}

		// Replace the user's subscriptions to ensure they are correct on re-seed.
		if err := db.Model(&user).Association("Subscriptions").Replace(s.Subscriptions); err != nil {
			log.Printf("[Seeder] Failed to set subscriptions for %q: %v", s.Email, err)
			continue
		}

		log.Printf("[Seeder] User ready: %s (ID=%d)", user.Name, user.ID)
	}
}
