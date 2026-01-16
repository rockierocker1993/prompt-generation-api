package services

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/repository"
)

type GeneralSettingService interface {
	Create(setting *models.GeneralSetting) error
	GetByID(id uint) (*models.GeneralSetting, error)
	GetAll() ([]models.GeneralSetting, error)
	Update(setting *models.GeneralSetting) error
	Delete(id uint) error
	GetByVersionID(versionID uint) (*models.GeneralSetting, error)
}

type generalSettingService struct {
	repo repository.GeneralSettingRepository
}

func NewGeneralSettingService(repo repository.GeneralSettingRepository) GeneralSettingService {
	return &generalSettingService{repo: repo}
}

func (s *generalSettingService) Create(setting *models.GeneralSetting) error {
	return s.repo.Create(setting)
}

func (s *generalSettingService) GetByID(id uint) (*models.GeneralSetting, error) {
	var setting models.GeneralSetting
	err := s.repo.FindByID(id, &setting)
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

func (s *generalSettingService) GetAll() ([]models.GeneralSetting, error) {
	var settings []models.GeneralSetting
	err := s.repo.FindAll(&settings)
	return settings, err
}

func (s *generalSettingService) Update(setting *models.GeneralSetting) error {
	return s.repo.Update(setting)
}

func (s *generalSettingService) Delete(id uint) error {
	return s.repo.Delete(id, &models.GeneralSetting{})
}

func (s *generalSettingService) GetByVersionID(versionID uint) (*models.GeneralSetting, error) {
	return s.repo.FindByVersionID(versionID)
}
