package routes

import (
	"prompt-generation-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	generalSettingHandler *handlers.GeneralSettingHandler,
	promptBlockHandler *handlers.PromptBlockHandler,
	promptConstraintHandler *handlers.PromptConstraintHandler,
	promptEvaluationHandler *handlers.PromptEvaluationHandler,
	promptHandler *handlers.PromptHandler,
	promptOutputHandler *handlers.PromptOutputHandler,
	promptTagHandler *handlers.PromptTagHandler,
	promptVersionHandler *handlers.PromptVersionHandler,
) {
	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Prompts
		prompts := v1.Group("/prompts")
		{
			prompts.POST("", promptHandler.Create)
			prompts.GET("", promptHandler.GetAll)
			prompts.GET("/:id", promptHandler.GetByID)
			prompts.PUT("/:id", promptHandler.Update)
			prompts.DELETE("/:id", promptHandler.Delete)
			prompts.GET("/type/:type", promptHandler.GetByType)
			prompts.GET("/active", promptHandler.GetActive)
		}

		// Prompt Versions
		versions := v1.Group("/versions")
		{
			versions.POST("", promptVersionHandler.Create)
			versions.GET("", promptVersionHandler.GetAll)
			versions.GET("/:id", promptVersionHandler.GetByID)
			versions.PUT("/:id", promptVersionHandler.Update)
			versions.DELETE("/:id", promptVersionHandler.Delete)
			versions.GET("/prompt/:promptId", promptVersionHandler.GetByPromptID)
			versions.PUT("/prompt/:promptId/active/:versionId", promptVersionHandler.SetActive)
		}

		// Prompt Blocks
		blocks := v1.Group("/blocks")
		{
			blocks.POST("", promptBlockHandler.Create)
			blocks.GET("", promptBlockHandler.GetAll)
			blocks.GET("/:id", promptBlockHandler.GetByID)
			blocks.PUT("/:id", promptBlockHandler.Update)
			blocks.DELETE("/:id", promptBlockHandler.Delete)
			blocks.GET("/version/:versionId", promptBlockHandler.GetByVersionID)
			blocks.PUT("/version/:versionId/reorder", promptBlockHandler.Reorder)
		}

		// Prompt Tags
		tags := v1.Group("/tags")
		{
			tags.POST("", promptTagHandler.CreateTag)
			tags.GET("", promptTagHandler.GetAllTags)
			tags.GET("/:id", promptTagHandler.GetTagByID)
			tags.PUT("/:id", promptTagHandler.UpdateTag)
			tags.DELETE("/:id", promptTagHandler.DeleteTag)
		}

		// Prompt Constraints
		constraints := v1.Group("/constraints")
		{
			constraints.POST("", promptConstraintHandler.CreateConstraint)
			constraints.GET("", promptConstraintHandler.GetAllConstraints)
			constraints.GET("/:id", promptConstraintHandler.GetConstraintByID)
			constraints.PUT("/:id", promptConstraintHandler.UpdateConstraint)
			constraints.DELETE("/:id", promptConstraintHandler.DeleteConstraint)
		}

		// General Settings
		settings := v1.Group("/settings")
		{
			settings.POST("", generalSettingHandler.CreateSetting)
			settings.GET("", generalSettingHandler.GetAllSettings)
			settings.GET("/:id", generalSettingHandler.GetSettingByID)
			settings.PUT("/:id", generalSettingHandler.UpdateSetting)
			settings.DELETE("/:id", generalSettingHandler.DeleteSetting)
		}

		// Prompt Outputs
		outputs := v1.Group("/outputs")
		{
			outputs.POST("", promptOutputHandler.CreateOutput)
			outputs.GET("", promptOutputHandler.GetAllOutputs)
			outputs.GET("/:id", promptOutputHandler.GetOutputByID)
			outputs.PUT("/:id", promptOutputHandler.UpdateOutput)
			outputs.DELETE("/:id", promptOutputHandler.DeleteOutput)
		}

		// Prompt Evaluations
		evaluations := v1.Group("/evaluations")
		{
			evaluations.POST("", promptEvaluationHandler.CreateEvaluation)
			evaluations.GET("", promptEvaluationHandler.GetAllEvaluations)
			evaluations.GET("/:id", promptEvaluationHandler.GetEvaluationByID)
			evaluations.PUT("/:id", promptEvaluationHandler.UpdateEvaluation)
			evaluations.DELETE("/:id", promptEvaluationHandler.DeleteEvaluation)
			evaluations.GET("/output/:outputId/scores", promptEvaluationHandler.GetEvaluationScores)
		}
	}
}
