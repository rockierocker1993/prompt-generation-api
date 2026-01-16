package models

import (
	"time"

	"gorm.io/gorm"
)

type PromptConstraint struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	PromptVersionId uint           `json:"prompt_version_id"`
	Type            string         `json:"type"`  // e.g., "EXCLUDE"
	Value           string         `json:"value"` // e.g., "some constraint value"
}
