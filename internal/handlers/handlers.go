package handlers

import (
	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// HomeHandler handles the root endpoint
func HomeHandler(c *gin.Context) {
	data := gin.H{
		"message": "Welcome to Prompt Generation API",
		"version": "1.0.0",
	}
	response.Success(c, data)
}

// HealthHandler handles health check endpoint
func HealthHandler(c *gin.Context) {
	data := gin.H{
		"status": "healthy",
	}
	response.Success(c, data)
}

// GeneratePromptHandler handles legacy prompt generation requests
func GeneratePromptHandler(c *gin.Context) {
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
