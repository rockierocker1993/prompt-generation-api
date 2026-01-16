package main

import (
	"log"

	"prompt-generation-api/config"
	"prompt-generation-api/internal/database"
	"prompt-generation-api/internal/database/migrations"
	"prompt-generation-api/internal/handlers"
	"prompt-generation-api/internal/repository"
	"prompt-generation-api/internal/routes"
	"prompt-generation-api/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	// Run database migrations
	if err := migrations.Migrate(database.GetDB()); err != nil {
		log.Fatal("Failed to run migrations: ", err)
	}
	log.Println("Database migrations completed successfully")

	// Initialize repositories
	repos := repository.NewRepositories(database.GetDB())

	// Initialize services
	promptService := services.NewPromptService(repos.Prompt)
	versionService := services.NewPromptVersionService(repos.PromptVersion)
	blockService := services.NewPromptBlockService(repos.PromptBlock)
	tagService := services.NewPromptTagService(repos.PromptTag)
	constraintService := services.NewPromptConstraintService(repos.PromptConstraint)
	settingService := services.NewGeneralSettingService(repos.GeneralSetting)
	outputService := services.NewPromptOutputService(repos.PromptOutput)
	evaluationService := services.NewPromptEvaluationService(repos.PromptEvaluation)

	// Initialize handlers
	promptHandler := handlers.NewPromptHandler(promptService)
	versionHandler := handlers.NewPromptVersionHandler(versionService)
	blockHandler := handlers.NewPromptBlockHandler(blockService)
	crudHandler := handlers.NewCRUDHandler(tagService, constraintService, settingService, outputService, evaluationService)
	oldHandlers := handlers.NewOldHandlers()

	// Set Gin mode
	gin.SetMode(cfg.Server.GinMode)

	// Create router
	r := gin.Default()

	// Setup routes
	routes.SetupRoutes(r, promptHandler, versionHandler, blockHandler, crudHandler, oldHandlers)

	// Run server
	log.Printf("Server starting on port %s", cfg.Server.Port)
	r.Run(":" + cfg.Server.Port)
}
