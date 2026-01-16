package models

import (
	"time"

	"gorm.io/gorm"
)

type Prompt struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string         `json:"name"`
	Type        string         `json:"type"`        // e.g., "IMAGE", "VIDEO"
	Status      string         `json:"status"`      // e.g., "ACTIVE", "DEPRECATED", "DEACTIVE"
	Description string         `json:"description"` // Store as comma-separated string
}
