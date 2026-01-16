package services

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/repository"
)

type PromptTagService interface {
	Create(tag *models.PromptTag) error
	GetByID(id uint) (*models.PromptTag, error)
	GetAll() ([]models.PromptTag, error)
	Update(tag *models.PromptTag) error
	Delete(id uint) error
	GetByPromptID(promptID uint) ([]models.PromptTag, error)
	BulkCreate(tags []models.PromptTag) error
}

type promptTagService struct {
	repo repository.PromptTagRepository
}

func NewPromptTagService(repo repository.PromptTagRepository) PromptTagService {
	return &promptTagService{repo: repo}
}

func (s *promptTagService) Create(tag *models.PromptTag) error {
	return s.repo.Create(tag)
}

func (s *promptTagService) GetByID(id uint) (*models.PromptTag, error) {
	var tag models.PromptTag
	err := s.repo.FindByID(id, &tag)
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (s *promptTagService) GetAll() ([]models.PromptTag, error) {
	var tags []models.PromptTag
	err := s.repo.FindAll(&tags)
	return tags, err
}

func (s *promptTagService) Update(tag *models.PromptTag) error {
	return s.repo.Update(tag)
}

func (s *promptTagService) Delete(id uint) error {
	return s.repo.Delete(id, &models.PromptTag{})
}

func (s *promptTagService) GetByPromptID(promptID uint) ([]models.PromptTag, error) {
	return s.repo.FindByPromptID(promptID)
}

func (s *promptTagService) BulkCreate(tags []models.PromptTag) error {
	return s.repo.BulkCreate(tags)
}
