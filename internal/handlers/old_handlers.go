package handlers

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// OldHandlers for backward compatibility
type OldHandlers struct{}

func NewOldHandlers() *OldHandlers {
	return &OldHandlers{}
}

// HomeHandler handles the root endpoint
func (h *OldHandlers) HomeHandler(c *gin.Context) {
	data := gin.H{
		"message": "Welcome to Prompt Generation API",
		"version": "1.0.0",
	}
	response.Success(c, data)
}

// HealthHandler handles health check endpoint
func (h *OldHandlers) HealthHandler(c *gin.Context) {
	data := gin.H{
		"status": "healthy",
	}
	response.Success(c, data)
}

// GeneratePromptHandler handles legacy prompt generation requests
func (h *OldHandlers) GeneratePromptHandler(c *gin.Context) {
	var req models.PromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", "Request tidak valid")
		return
	}

	prompt := services.GeneratePrompt(req)

	data := models.PromptResponse{
		Prompt: prompt,
		Status: "success",
	}

	response.Success(c, data)
}
