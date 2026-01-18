package models

import (
	"time"

	"gorm.io/gorm"
)

type PromptTag struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	PromptId  uint           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"prompt_id"`
	Prompt    *Prompt        `gorm:"foreignKey:PromptId" json:"-"`
	Tag       string         `json:"tag"`
}

/*
CREATE TABLE prompt_tags (
    id          UUID PRIMARY KEY,
    prompt_id   UUID REFERENCES prompts(id),
    tag         VARCHAR(50)
);

*/
