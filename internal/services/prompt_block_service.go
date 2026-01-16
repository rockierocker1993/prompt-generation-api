package services

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/repository"
)

type PromptBlockService interface {
	Create(block *models.PromptBlock) error
	GetByID(id uint) (*models.PromptBlock, error)
	GetAll() ([]models.PromptBlock, error)
	Update(block *models.PromptBlock) error
	Delete(id uint) error
	GetByVersionID(versionID uint) ([]models.PromptBlock, error)
	Reorder(versionID uint, blockIDs []uint) error
}

type promptBlockService struct {
	repo repository.PromptBlockRepository
}

func NewPromptBlockService(repo repository.PromptBlockRepository) PromptBlockService {
	return &promptBlockService{repo: repo}
}

func (s *promptBlockService) Create(block *models.PromptBlock) error {
	return s.repo.Create(block)
}

func (s *promptBlockService) GetByID(id uint) (*models.PromptBlock, error) {
	var block models.PromptBlock
	err := s.repo.FindByID(id, &block)
	if err != nil {
		return nil, err
	}
	return &block, nil
}

func (s *promptBlockService) GetAll() ([]models.PromptBlock, error) {
	var blocks []models.PromptBlock
	err := s.repo.FindAll(&blocks)
	return blocks, err
}

func (s *promptBlockService) Update(block *models.PromptBlock) error {
	return s.repo.Update(block)
}

func (s *promptBlockService) Delete(id uint) error {
	return s.repo.Delete(id, &models.PromptBlock{})
}

func (s *promptBlockService) GetByVersionID(versionID uint) ([]models.PromptBlock, error) {
	return s.repo.FindByVersionID(versionID)
}

func (s *promptBlockService) Reorder(versionID uint, blockIDs []uint) error {
	return s.repo.ReorderBlocks(versionID, blockIDs)
}
