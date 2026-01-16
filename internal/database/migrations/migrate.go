package migrations

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

// Migrate runs all database migrations
func Migrate(db *gorm.DB) error {
	// Auto migrate all models in correct order (parent tables first)
	return db.AutoMigrate(
		&models.Prompt{},
		&models.PromptVersion{},
		&models.PromptBlock{},
		&models.PromptTag{},
		&models.PromptConstraint{},
		&models.GeneralSetting{},
		&models.PromptOutput{},
		&models.PromptEvaluation{},
	)
}

// Drop drops all tables (use with caution!)
func Drop(db *gorm.DB) error {
	// Drop in reverse order (child tables first)
	return db.Migrator().DropTable(
		&models.PromptEvaluation{},
		&models.PromptOutput{},
		&models.GeneralSetting{},
		&models.PromptConstraint{},
		&models.PromptTag{},
		&models.PromptBlock{},
		&models.PromptVersion{},
		&models.Prompt{},
	)
}

// Seed seeds initial data (optional)
func Seed(db *gorm.DB) error {
	// Tambahkan seed data di sini jika diperlukan
	// Contoh:
	// prompts := []models.Prompt{
	// 	{Topic: "Example", Context: "Test", Style: "Casual", Keywords: "test,example", Prompt: "This is a test prompt"},
	// }
	// return db.Create(&prompts).Error
	return nil
}
