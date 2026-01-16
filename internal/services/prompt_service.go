package services

import (
	"fmt"
	"strings"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/repository"
)

// PromptService interface
type PromptService interface {
	Create(prompt *models.Prompt) error
	GetByID(id uint) (*models.Prompt, error)
	GetAll() ([]models.Prompt, error)
	Update(prompt *models.Prompt) error
	Delete(id uint) error
	GetByType(promptType string) ([]models.Prompt, error)
	GetByStatus(status string) ([]models.Prompt, error)
	GetActive() ([]models.Prompt, error)
}

type promptService struct {
	repo repository.PromptRepository
}

func NewPromptService(repo repository.PromptRepository) PromptService {
	return &promptService{repo: repo}
}

func (s *promptService) Create(prompt *models.Prompt) error {
	return s.repo.Create(prompt)
}

func (s *promptService) GetByID(id uint) (*models.Prompt, error) {
	var prompt models.Prompt
	err := s.repo.FindByID(id, &prompt)
	if err != nil {
		return nil, err
	}
	return &prompt, nil
}

func (s *promptService) GetAll() ([]models.Prompt, error) {
	var prompts []models.Prompt
	err := s.repo.FindAll(&prompts)
	return prompts, err
}

func (s *promptService) Update(prompt *models.Prompt) error {
	return s.repo.Update(prompt)
}

func (s *promptService) Delete(id uint) error {
	return s.repo.Delete(id, &models.Prompt{})
}

func (s *promptService) GetByType(promptType string) ([]models.Prompt, error) {
	return s.repo.FindByType(promptType)
}

func (s *promptService) GetByStatus(status string) ([]models.Prompt, error) {
	return s.repo.FindByStatus(status)
}

func (s *promptService) GetActive() ([]models.Prompt, error) {
	return s.repo.FindActivePrompts()
}

// GeneratePrompt creates a prompt based on the request
func GeneratePrompt(req models.PromptRequest) string {
	var parts []string

	if req.Topic != "" {
		parts = append(parts, fmt.Sprintf("Topic: %s", req.Topic))
	}

	if req.Context != "" {
		parts = append(parts, fmt.Sprintf("Context: %s", req.Context))
	}

	if req.Style != "" {
		parts = append(parts, fmt.Sprintf("Style: %s", req.Style))
	}

	if len(req.Keywords) > 0 {
		parts = append(parts, fmt.Sprintf("Keywords: %s", strings.Join(req.Keywords, ", ")))
	}

	if len(parts) == 0 {
		return "Please provide a topic to generate a prompt."
	}

	prompt := strings.Join(parts, "\n")

	if req.MaxLength > 0 && len(prompt) > req.MaxLength {
		prompt = prompt[:req.MaxLength] + "..."
	}

	return prompt
}
