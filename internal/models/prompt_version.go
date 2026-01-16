package models

import (
	"time"

	"gorm.io/gorm"
)

type PromptVersion struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	PromptId  uint           `json:"prompt_id"`
	Version   string         `json:"version"` // e.g., "1.0.0"
	Model     string         `json:"model"`   // e.g., "SDXL", "DALLE"
	IsActive  bool           `json:"is_active"`
	Notes     string         `json:"notes"`
}
