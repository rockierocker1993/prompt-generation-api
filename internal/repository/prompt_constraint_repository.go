package repository

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

type PromptConstraintRepository interface {
	BaseRepository
	FindByVersionID(versionID uint) ([]models.PromptConstraint, error)
	FindByType(constraintType string) ([]models.PromptConstraint, error)
	DeleteByVersionID(versionID uint) error
}

type promptConstraintRepository struct {
	*Repository
}

func NewPromptConstraintRepository(db *gorm.DB) PromptConstraintRepository {
	return &promptConstraintRepository{
		Repository: NewRepository(db),
	}
}

func (r *promptConstraintRepository) FindByVersionID(versionID uint) ([]models.PromptConstraint, error) {
	var constraints []models.PromptConstraint
	err := r.DB.Where("prompt_version_id = ?", versionID).Find(&constraints).Error
	return constraints, err
}

func (r *promptConstraintRepository) FindByType(constraintType string) ([]models.PromptConstraint, error) {
	var constraints []models.PromptConstraint
	err := r.DB.Where("type = ?", constraintType).Find(&constraints).Error
	return constraints, err
}

func (r *promptConstraintRepository) DeleteByVersionID(versionID uint) error {
	return r.DB.Where("prompt_version_id = ?", versionID).Delete(&models.PromptConstraint{}).Error
}
