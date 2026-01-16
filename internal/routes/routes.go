package routes

import (
	"prompt-generation-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	promptHandler *handlers.PromptHandler,
	versionHandler *handlers.PromptVersionHandler,
	blockHandler *handlers.PromptBlockHandler,
	crudHandler *handlers.CRUDHandler,
	oldHandlers *handlers.OldHandlers,
) {
	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Health and home routes
		v1.GET("/health", oldHandlers.HealthHandler)
		v1.GET("/", oldHandlers.HomeHandler)
		v1.POST("/generate-prompt", oldHandlers.GeneratePromptHandler)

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
			versions.POST("", versionHandler.Create)
			versions.GET("", versionHandler.GetAll)
			versions.GET("/:id", versionHandler.GetByID)
			versions.PUT("/:id", versionHandler.Update)
			versions.DELETE("/:id", versionHandler.Delete)
			versions.GET("/prompt/:promptId", versionHandler.GetByPromptID)
			versions.PUT("/prompt/:promptId/active/:versionId", versionHandler.SetActive)
		}

		// Prompt Blocks
		blocks := v1.Group("/blocks")
		{
			blocks.POST("", blockHandler.Create)
			blocks.GET("", blockHandler.GetAll)
			blocks.GET("/:id", blockHandler.GetByID)
			blocks.PUT("/:id", blockHandler.Update)
			blocks.DELETE("/:id", blockHandler.Delete)
			blocks.GET("/version/:versionId", blockHandler.GetByVersionID)
			blocks.PUT("/version/:versionId/reorder", blockHandler.Reorder)
		}

		// Prompt Tags
		tags := v1.Group("/tags")
		{
			tags.POST("", crudHandler.CreateTag)
			tags.GET("", crudHandler.GetAllTags)
			tags.GET("/:id", crudHandler.GetTagByID)
			tags.PUT("/:id", crudHandler.UpdateTag)
			tags.DELETE("/:id", crudHandler.DeleteTag)
		}

		// Prompt Constraints
		constraints := v1.Group("/constraints")
		{
			constraints.POST("", crudHandler.CreateConstraint)
			constraints.GET("", crudHandler.GetAllConstraints)
			constraints.GET("/:id", crudHandler.GetConstraintByID)
			constraints.PUT("/:id", crudHandler.UpdateConstraint)
			constraints.DELETE("/:id", crudHandler.DeleteConstraint)
		}

		// General Settings
		settings := v1.Group("/settings")
		{
			settings.POST("", crudHandler.CreateSetting)
			settings.GET("", crudHandler.GetAllSettings)
			settings.GET("/:id", crudHandler.GetSettingByID)
			settings.PUT("/:id", crudHandler.UpdateSetting)
			settings.DELETE("/:id", crudHandler.DeleteSetting)
		}

		// Prompt Outputs
		outputs := v1.Group("/outputs")
		{
			outputs.POST("", crudHandler.CreateOutput)
			outputs.GET("", crudHandler.GetAllOutputs)
			outputs.GET("/:id", crudHandler.GetOutputByID)
			outputs.PUT("/:id", crudHandler.UpdateOutput)
			outputs.DELETE("/:id", crudHandler.DeleteOutput)
		}

		// Prompt Evaluations
		evaluations := v1.Group("/evaluations")
		{
			evaluations.POST("", crudHandler.CreateEvaluation)
			evaluations.GET("", crudHandler.GetAllEvaluations)
			evaluations.GET("/:id", crudHandler.GetEvaluationByID)
			evaluations.PUT("/:id", crudHandler.UpdateEvaluation)
			evaluations.DELETE("/:id", crudHandler.DeleteEvaluation)
			evaluations.GET("/output/:outputId/scores", crudHandler.GetEvaluationScores)
		}
	}
}
