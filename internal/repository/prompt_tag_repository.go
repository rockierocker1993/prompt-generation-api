package repository

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

type PromptTagRepository interface {
	BaseRepository
	FindByPromptID(promptID uint) ([]models.PromptTag, error)
	FindByTag(tag string) ([]models.PromptTag, error)
	DeleteByPromptID(promptID uint) error
	BulkCreate(tags []models.PromptTag) error
}

type promptTagRepository struct {
	*Repository
}

func NewPromptTagRepository(db *gorm.DB) PromptTagRepository {
	return &promptTagRepository{
		Repository: NewRepository(db),
	}
}

func (r *promptTagRepository) FindByPromptID(promptID uint) ([]models.PromptTag, error) {
	var tags []models.PromptTag
	err := r.DB.Where("prompt_id = ?", promptID).Find(&tags).Error
	return tags, err
}

func (r *promptTagRepository) FindByTag(tag string) ([]models.PromptTag, error) {
	var tags []models.PromptTag
	err := r.DB.Where("tag = ?", tag).Find(&tags).Error
	return tags, err
}

func (r *promptTagRepository) DeleteByPromptID(promptID uint) error {
	return r.DB.Where("prompt_id = ?", promptID).Delete(&models.PromptTag{}).Error
}

func (r *promptTagRepository) BulkCreate(tags []models.PromptTag) error {
	return r.DB.Create(&tags).Error
}
