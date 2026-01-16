package repository

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

type GeneralSettingRepository interface {
	BaseRepository
	FindByVersionID(versionID uint) (*models.GeneralSetting, error)
	UpdateByVersionID(versionID uint, setting *models.GeneralSetting) error
}

type generalSettingRepository struct {
	*Repository
}

func NewGeneralSettingRepository(db *gorm.DB) GeneralSettingRepository {
	return &generalSettingRepository{
		Repository: NewRepository(db),
	}
}

func (r *generalSettingRepository) FindByVersionID(versionID uint) (*models.GeneralSetting, error) {
	var setting models.GeneralSetting
	err := r.DB.Where("prompt_version_id = ?", versionID).First(&setting).Error
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

func (r *generalSettingRepository) UpdateByVersionID(versionID uint, setting *models.GeneralSetting) error {
	return r.DB.Model(&models.GeneralSetting{}).Where("prompt_version_id = ?", versionID).Updates(setting).Error
}
