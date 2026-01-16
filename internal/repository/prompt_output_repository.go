package repository

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

type PromptOutputRepository interface {
	BaseRepository
	FindByVersionID(versionID uint) ([]models.PromptOutput, error)
	FindByType(outputType string) ([]models.PromptOutput, error)
	CountByVersionID(versionID uint) (int64, error)
}

type promptOutputRepository struct {
	*Repository
}

func NewPromptOutputRepository(db *gorm.DB) PromptOutputRepository {
	return &promptOutputRepository{
		Repository: NewRepository(db),
	}
}

func (r *promptOutputRepository) FindByVersionID(versionID uint) ([]models.PromptOutput, error) {
	var outputs []models.PromptOutput
	err := r.DB.Where("prompt_version_id = ?", versionID).Order("created_at desc").Find(&outputs).Error
	return outputs, err
}

func (r *promptOutputRepository) FindByType(outputType string) ([]models.PromptOutput, error) {
	var outputs []models.PromptOutput
	err := r.DB.Where("output_type = ?", outputType).Find(&outputs).Error
	return outputs, err
}

func (r *promptOutputRepository) CountByVersionID(versionID uint) (int64, error) {
	var count int64
	err := r.DB.Model(&models.PromptOutput{}).Where("prompt_version_id = ?", versionID).Count(&count).Error
	return count, err
}
