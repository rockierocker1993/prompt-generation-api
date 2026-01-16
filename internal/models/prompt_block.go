package models

import (
	"time"

	"gorm.io/gorm"
)

// Prompt model untuk menyimpan prompt yang di-generate
type PromptBlock struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	PromptVersionId uint           `json:"prompt_version_id"`
	Type            string         `json:"type"`    // e.g., "IMAGE", "VIDEO"
	Content         string         `json:"content"` // e.g., "ACTIVE", "DEPRECATED", "DEACTIVE"
	Order           int            `json:"order"`   // Store as comma-separated string
}
