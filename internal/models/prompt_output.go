package models

import (
	"time"

	"gorm.io/gorm"
)

type PromptOutput struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	PromptVersionId uint           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"prompt_version_id"`
	PromptVersion   *PromptVersion `gorm:"foreignKey:PromptVersionId" json:"-"`
	OutputURL       string         `json:"output_url"`
	OutputType      string         `json:"output_type"` // IMAGE / VIDEO
}

/*
	CREATE TABLE prompt_outputs (
    id                  UUID PRIMARY KEY,
    prompt_version_id   UUID NOT NULL REFERENCES prompt_versions(id),
    output_url          TEXT NOT NULL,
    output_type         VARCHAR(20), -- IMAGE / VIDEO
    generated_at        TIMESTAMP DEFAULT now()
);


*/
