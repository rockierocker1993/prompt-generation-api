package repository

import "gorm.io/gorm"

// Repositories holds all repository instances
type Repositories struct {
	Prompt           PromptRepository
	PromptVersion    PromptVersionRepository
	PromptBlock      PromptBlockRepository
	PromptTag        PromptTagRepository
	PromptConstraint PromptConstraintRepository
	GeneralSetting   GeneralSettingRepository
	PromptOutput     PromptOutputRepository
	PromptEvaluation PromptEvaluationRepository
}

// NewRepositories creates all repository instances
func NewRepositories(db *gorm.DB) *Repositories {
	return &Repositories{
		Prompt:           NewPromptRepository(db),
		PromptVersion:    NewPromptVersionRepository(db),
		PromptBlock:      NewPromptBlockRepository(db),
		PromptTag:        NewPromptTagRepository(db),
		PromptConstraint: NewPromptConstraintRepository(db),
		GeneralSetting:   NewGeneralSettingRepository(db),
		PromptOutput:     NewPromptOutputRepository(db),
		PromptEvaluation: NewPromptEvaluationRepository(db),
	}
}
