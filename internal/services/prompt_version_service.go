package services

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/repository"
)

type PromptVersionService interface {
	Create(version *models.PromptVersion) error
	GetByID(id uint) (*models.PromptVersion, error)
	GetAll() ([]models.PromptVersion, error)
	Update(version *models.PromptVersion) error
	Delete(id uint) error
	GetByPromptID(promptID uint) ([]models.PromptVersion, error)
	GetActiveByPromptID(promptID uint) (*models.PromptVersion, error)
	SetActive(promptID uint, versionID uint) error
}

type promptVersionService struct {
	repo repository.PromptVersionRepository
}

func NewPromptVersionService(repo repository.PromptVersionRepository) PromptVersionService {
	return &promptVersionService{repo: repo}
}

func (s *promptVersionService) Create(version *models.PromptVersion) error {
	return s.repo.Create(version)
}

func (s *promptVersionService) GetByID(id uint) (*models.PromptVersion, error) {
	var version models.PromptVersion
	err := s.repo.FindByID(id, &version)
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func (s *promptVersionService) GetAll() ([]models.PromptVersion, error) {
	var versions []models.PromptVersion
	err := s.repo.FindAll(&versions)
	return versions, err
}

func (s *promptVersionService) Update(version *models.PromptVersion) error {
	return s.repo.Update(version)
}

func (s *promptVersionService) Delete(id uint) error {
	return s.repo.Delete(id, &models.PromptVersion{})
}

func (s *promptVersionService) GetByPromptID(promptID uint) ([]models.PromptVersion, error) {
	return s.repo.FindByPromptID(promptID)
}

func (s *promptVersionService) GetActiveByPromptID(promptID uint) (*models.PromptVersion, error) {
	return s.repo.FindActiveByPromptID(promptID)
}

func (s *promptVersionService) SetActive(promptID uint, versionID uint) error {
	return s.repo.SetActiveVersion(promptID, versionID)
}
