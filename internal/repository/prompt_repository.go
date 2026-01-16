package repository

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

type PromptRepository interface {
	BaseRepository
	FindByName(name string) (*models.Prompt, error)
	FindByType(promptType string) ([]models.Prompt, error)
	FindByStatus(status string) ([]models.Prompt, error)
	FindActivePrompts() ([]models.Prompt, error)
}

type promptRepository struct {
	*Repository
}

func NewPromptRepository(db *gorm.DB) PromptRepository {
	return &promptRepository{
		Repository: NewRepository(db),
	}
}

func (r *promptRepository) FindByName(name string) (*models.Prompt, error) {
	var prompt models.Prompt
	err := r.DB.Where("name = ?", name).First(&prompt).Error
	if err != nil {
		return nil, err
	}
	return &prompt, nil
}

func (r *promptRepository) FindByType(promptType string) ([]models.Prompt, error) {
	var prompts []models.Prompt
	err := r.DB.Where("type = ?", promptType).Find(&prompts).Error
	return prompts, err
}

func (r *promptRepository) FindByStatus(status string) ([]models.Prompt, error) {
	var prompts []models.Prompt
	err := r.DB.Where("status = ?", status).Find(&prompts).Error
	return prompts, err
}

func (r *promptRepository) FindActivePrompts() ([]models.Prompt, error) {
	var prompts []models.Prompt
	err := r.DB.Where("status = ?", "ACTIVE").Find(&prompts).Error
	return prompts, err
}
