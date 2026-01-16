package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type PromptEvaluationHandler struct {
	service services.PromptEvaluationService
}

func NewPromptEvaluationHandler(service services.PromptEvaluationService) *PromptEvaluationHandler {
	return &PromptEvaluationHandler{service: service}
}

// PromptEvaluation Handlers
func (h *PromptEvaluationHandler) CreateEvaluation(c *gin.Context) {
	var evaluation models.PromptEvaluation
	if err := c.ShouldBindJSON(&evaluation); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.service.Create(&evaluation); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, evaluation)
}

func (h *PromptEvaluationHandler) GetEvaluationByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	evaluation, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, evaluation)
}

func (h *PromptEvaluationHandler) GetAllEvaluations(c *gin.Context) {
	evaluations, err := h.service.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, evaluations)
}

func (h *PromptEvaluationHandler) UpdateEvaluation(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var evaluation models.PromptEvaluation
	if err := c.ShouldBindJSON(&evaluation); err != nil {
		response.BadRequest(c)
		return
	}
	evaluation.ID = uint(id)
	if err := h.service.Update(&evaluation); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, evaluation)
}

func (h *PromptEvaluationHandler) DeleteEvaluation(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}

func (h *PromptEvaluationHandler) GetEvaluationScores(c *gin.Context) {
	outputID, _ := strconv.ParseUint(c.Param("outputId"), 10, 32)
	scores, err := h.service.GetAverageScores(uint(outputID))
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, scores)
}
