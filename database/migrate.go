package database

import (
	"expense-tracker-api/models"
	"log"
)

// Migrate runs auto migration for all models
func Migrate() {
	log.Println("Running database migrations...")

	err := DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Expense{},
	)

	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migration completed")

	// Seed default categories
	SeedCategories()
}

// SeedCategories inserts default categories
func SeedCategories() {
	categories := []models.Category{
		{Name: "Food"},
		{Name: "Transport"},
		{Name: "Entertainment"},
		{Name: "Shopping"},
		{Name: "Bills"},
		{Name: "Health"},
		{Name: "Education"},
		{Name: "Others"},
	}

	for _, category := range categories {
		// Check if category already exists
		var existing models.Category
		result := DB.Where("name = ?", category.Name).First(&existing)

		if result.Error != nil {
			// Category doesn't exist, create it
			if err := DB.Create(&category).Error; err != nil {
				log.Printf("Failed to seed category %s: %v", category.Name, err)
			}
		}
	}

	log.Println("Default categories seeded")
}
