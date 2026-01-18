package models

import (
	"time"

	"gorm.io/gorm"
)

type GeneralSetting struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	PromptVersionId uint           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"prompt_version_id"`
	PromptVersion   *PromptVersion `gorm:"foreignKey:PromptVersionId" json:"-"`
	AspectRatio     string         `json:"aspect_ratio"`
	Steps           int            `json:"steps"`
	Guidance        float64        `json:"guidance"`
	Seed            string         `json:"seed"`
	Resolution      string         `json:"resolution"`
}

/*
	CREATE TABLE generation_settings (
    id                  UUID PRIMARY KEY,
    prompt_version_id   UUID NOT NULL REFERENCES prompt_versions(id),
    aspect_ratio        VARCHAR(10),
    steps               INT,
    guidance             NUMERIC(4,2),
    seed                VARCHAR(50),
    resolution          VARCHAR(20)
);

*/
