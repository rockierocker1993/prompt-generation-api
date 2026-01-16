package services

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/repository"
)

type PromptConstraintService interface {
	Create(constraint *models.PromptConstraint) error
	GetByID(id uint) (*models.PromptConstraint, error)
	GetAll() ([]models.PromptConstraint, error)
	Update(constraint *models.PromptConstraint) error
	Delete(id uint) error
	GetByVersionID(versionID uint) ([]models.PromptConstraint, error)
}

type promptConstraintService struct {
	repo repository.PromptConstraintRepository
}

func NewPromptConstraintService(repo repository.PromptConstraintRepository) PromptConstraintService {
	return &promptConstraintService{repo: repo}
}

func (s *promptConstraintService) Create(constraint *models.PromptConstraint) error {
	return s.repo.Create(constraint)
}

func (s *promptConstraintService) GetByID(id uint) (*models.PromptConstraint, error) {
	var constraint models.PromptConstraint
	err := s.repo.FindByID(id, &constraint)
	if err != nil {
		return nil, err
	}
	return &constraint, nil
}

func (s *promptConstraintService) GetAll() ([]models.PromptConstraint, error) {
	var constraints []models.PromptConstraint
	err := s.repo.FindAll(&constraints)
	return constraints, err
}

func (s *promptConstraintService) Update(constraint *models.PromptConstraint) error {
	return s.repo.Update(constraint)
}

func (s *promptConstraintService) Delete(id uint) error {
	return s.repo.Delete(id, &models.PromptConstraint{})
}

func (s *promptConstraintService) GetByVersionID(versionID uint) ([]models.PromptConstraint, error) {
	return s.repo.FindByVersionID(versionID)
}
