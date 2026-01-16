package repository

import (
	"prompt-generation-api/internal/models"

	"gorm.io/gorm"
)

type PromptEvaluationRepository interface {
	BaseRepository
	FindByOutputID(outputID uint) ([]models.PromptEvaluation, error)
	FindCommercialReady() ([]models.PromptEvaluation, error)
	GetAverageScoresByOutputID(outputID uint) (map[string]float64, error)
}

type promptEvaluationRepository struct {
	*Repository
}

func NewPromptEvaluationRepository(db *gorm.DB) PromptEvaluationRepository {
	return &promptEvaluationRepository{
		Repository: NewRepository(db),
	}
}

func (r *promptEvaluationRepository) FindByOutputID(outputID uint) ([]models.PromptEvaluation, error) {
	var evaluations []models.PromptEvaluation
	err := r.DB.Where("prompt_output_id = ?", outputID).Find(&evaluations).Error
	return evaluations, err
}

func (r *promptEvaluationRepository) FindCommercialReady() ([]models.PromptEvaluation, error) {
	var evaluations []models.PromptEvaluation
	err := r.DB.Where("commercial_ready = ?", true).Find(&evaluations).Error
	return evaluations, err
}

func (r *promptEvaluationRepository) GetAverageScoresByOutputID(outputID uint) (map[string]float64, error) {
	var result struct {
		AvgStyleConsistency float64
		AvgDetailQuality    float64
		AvgEmotionAccuracy  float64
	}

	err := r.DB.Model(&models.PromptEvaluation{}).
		Where("prompt_output_id = ?", outputID).
		Select("AVG(style_consistency) as avg_style_consistency, AVG(detail_quality) as avg_detail_quality, AVG(emotion_accuracy) as avg_emotion_accuracy").
		Scan(&result).Error

	if err != nil {
		return nil, err
	}

	scores := map[string]float64{
		"style_consistency": result.AvgStyleConsistency,
		"detail_quality":    result.AvgDetailQuality,
		"emotion_accuracy":  result.AvgEmotionAccuracy,
	}

	return scores, nil
}
