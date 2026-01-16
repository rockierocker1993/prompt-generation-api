package services

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/repository"
)

type PromptOutputService interface {
	Create(output *models.PromptOutput) error
	GetByID(id uint) (*models.PromptOutput, error)
	GetAll() ([]models.PromptOutput, error)
	Update(output *models.PromptOutput) error
	Delete(id uint) error
	GetByVersionID(versionID uint) ([]models.PromptOutput, error)
}

type promptOutputService struct {
	repo repository.PromptOutputRepository
}

func NewPromptOutputService(repo repository.PromptOutputRepository) PromptOutputService {
	return &promptOutputService{repo: repo}
}

func (s *promptOutputService) Create(output *models.PromptOutput) error {
	return s.repo.Create(output)
}

func (s *promptOutputService) GetByID(id uint) (*models.PromptOutput, error) {
	var output models.PromptOutput
	err := s.repo.FindByID(id, &output)
	if err != nil {
		return nil, err
	}
	return &output, nil
}

func (s *promptOutputService) GetAll() ([]models.PromptOutput, error) {
	var outputs []models.PromptOutput
	err := s.repo.FindAll(&outputs)
	return outputs, err
}

func (s *promptOutputService) Update(output *models.PromptOutput) error {
	return s.repo.Update(output)
}

func (s *promptOutputService) Delete(id uint) error {
	return s.repo.Delete(id, &models.PromptOutput{})
}

func (s *promptOutputService) GetByVersionID(versionID uint) ([]models.PromptOutput, error) {
	return s.repo.FindByVersionID(versionID)
}
