package services

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/repository"
)

type PromptEvaluationService interface {
	Create(evaluation *models.PromptEvaluation) error
	GetByID(id uint) (*models.PromptEvaluation, error)
	GetAll() ([]models.PromptEvaluation, error)
	Update(evaluation *models.PromptEvaluation) error
	Delete(id uint) error
	GetByOutputID(outputID uint) ([]models.PromptEvaluation, error)
	GetAverageScores(outputID uint) (map[string]float64, error)
}

type promptEvaluationService struct {
	repo repository.PromptEvaluationRepository
}

func NewPromptEvaluationService(repo repository.PromptEvaluationRepository) PromptEvaluationService {
	return &promptEvaluationService{repo: repo}
}

func (s *promptEvaluationService) Create(evaluation *models.PromptEvaluation) error {
	return s.repo.Create(evaluation)
}

func (s *promptEvaluationService) GetByID(id uint) (*models.PromptEvaluation, error) {
	var evaluation models.PromptEvaluation
	err := s.repo.FindByID(id, &evaluation)
	if err != nil {
		return nil, err
	}
	return &evaluation, nil
}

func (s *promptEvaluationService) GetAll() ([]models.PromptEvaluation, error) {
	var evaluations []models.PromptEvaluation
	err := s.repo.FindAll(&evaluations)
	return evaluations, err
}

func (s *promptEvaluationService) Update(evaluation *models.PromptEvaluation) error {
	return s.repo.Update(evaluation)
}

func (s *promptEvaluationService) Delete(id uint) error {
	return s.repo.Delete(id, &models.PromptEvaluation{})
}

func (s *promptEvaluationService) GetByOutputID(outputID uint) ([]models.PromptEvaluation, error) {
	return s.repo.FindByOutputID(outputID)
}

func (s *promptEvaluationService) GetAverageScores(outputID uint) (map[string]float64, error) {
	return s.repo.GetAverageScoresByOutputID(outputID)
}
