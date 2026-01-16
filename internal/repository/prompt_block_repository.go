package repository

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

type PromptBlockRepository interface {
	BaseRepository
	FindByVersionID(versionID uint) ([]models.PromptBlock, error)
	FindByType(blockType string) ([]models.PromptBlock, error)
	ReorderBlocks(versionID uint, blockIDs []uint) error
}

type promptBlockRepository struct {
	*Repository
}

func NewPromptBlockRepository(db *gorm.DB) PromptBlockRepository {
	return &promptBlockRepository{
		Repository: NewRepository(db),
	}
}

func (r *promptBlockRepository) FindByVersionID(versionID uint) ([]models.PromptBlock, error) {
	var blocks []models.PromptBlock
	err := r.DB.Where("prompt_version_id = ?", versionID).Order("order asc").Find(&blocks).Error
	return blocks, err
}

func (r *promptBlockRepository) FindByType(blockType string) ([]models.PromptBlock, error) {
	var blocks []models.PromptBlock
	err := r.DB.Where("type = ?", blockType).Find(&blocks).Error
	return blocks, err
}

func (r *promptBlockRepository) ReorderBlocks(versionID uint, blockIDs []uint) error {
	for i, blockID := range blockIDs {
		if err := r.DB.Model(&models.PromptBlock{}).Where("id = ? AND prompt_version_id = ?", blockID, versionID).Update("order", i+1).Error; err != nil {
			return err
		}
	}
	return nil
}
