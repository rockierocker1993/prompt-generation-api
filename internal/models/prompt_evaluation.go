package models

import (
	"time"

	"gorm.io/gorm"
)

type PromptEvaluation struct {
	ID               uint           `gorm:"primarykey" json:"id"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
	PromptOutputId   uint           `json:"prompt_output_id"`
	StyleConsistency int            `json:"style_consistency"`
	DetailQuality    int            `json:"detail_quality"`
	EmotionAccuracy  int            `json:"emotion_accuracy"`
	CommercialReady  bool           `json:"commercial_ready"`
	Notes            string         `json:"notes"`
}

/*
CREATE TABLE prompt_evaluations (
    id                  UUID PRIMARY KEY,
    prompt_output_id    UUID NOT NULL REFERENCES prompt_outputs(id),
    style_consistency   INT,
    detail_quality      INT,
    emotion_accuracy    INT,
    commercial_ready    BOOLEAN,
    notes               TEXT,
    evaluated_at        TIMESTAMP DEFAULT now()
);
*/
