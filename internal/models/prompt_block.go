package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// ContentJSON represents the JSON structure for block content
type ContentJSON map[string]interface{}

// Scan implements sql.Scanner interface
func (c *ContentJSON) Scan(value interface{}) error {
	if value == nil {
		*c = ContentJSON{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, c)
}

// Value implements driver.Valuer interface
func (c ContentJSON) Value() (driver.Value, error) {
	if c == nil {
		return nil, nil
	}
	return json.Marshal(c)
}

// Prompt model untuk menyimpan prompt yang di-generate
type PromptBlock struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	PromptVersionId uint           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"prompt_version_id"`
	PromptVersion   *PromptVersion `gorm:"foreignKey:PromptVersionId" json:"-"`
	Type            string         `json:"type"`                      // e.g., "TEXT", "STYLE", "SUBJECT"
	Content         ContentJSON    `gorm:"type:jsonb" json:"content"` // JSON object for flexible content
	Order           int            `json:"order"`                     // Store as comma-separated string
}
