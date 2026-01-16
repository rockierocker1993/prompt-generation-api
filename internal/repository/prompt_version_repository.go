package repository

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

type PromptVersionRepository interface {
	BaseRepository
	FindByPromptID(promptID uint) ([]models.PromptVersion, error)
	FindActiveByPromptID(promptID uint) (*models.PromptVersion, error)
	FindByModel(model string) ([]models.PromptVersion, error)
	SetActiveVersion(promptID uint, versionID uint) error
}

type promptVersionRepository struct {
	*Repository
}

func NewPromptVersionRepository(db *gorm.DB) PromptVersionRepository {
	return &promptVersionRepository{
		Repository: NewRepository(db),
	}
}

func (r *promptVersionRepository) FindByPromptID(promptID uint) ([]models.PromptVersion, error) {
	var versions []models.PromptVersion
	err := r.DB.Where("prompt_id = ?", promptID).Order("created_at desc").Find(&versions).Error
	return versions, err
}

func (r *promptVersionRepository) FindActiveByPromptID(promptID uint) (*models.PromptVersion, error) {
	var version models.PromptVersion
	err := r.DB.Where("prompt_id = ? AND is_active = ?", promptID, true).First(&version).Error
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func (r *promptVersionRepository) FindByModel(model string) ([]models.PromptVersion, error) {
	var versions []models.PromptVersion
	err := r.DB.Where("model = ?", model).Find(&versions).Error
	return versions, err
}

func (r *promptVersionRepository) SetActiveVersion(promptID uint, versionID uint) error {
	// Deactivate all versions for this prompt
	if err := r.DB.Model(&models.PromptVersion{}).Where("prompt_id = ?", promptID).Update("is_active", false).Error; err != nil {
		return err
	}
	// Activate the specified version
	return r.DB.Model(&models.PromptVersion{}).Where("id = ?", versionID).Update("is_active", true).Error
}
