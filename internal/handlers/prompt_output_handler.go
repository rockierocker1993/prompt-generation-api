package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type PromptOutputHandler struct {
	service services.PromptOutputService
}

func NewPromptOutputHandler(service services.PromptOutputService) *PromptOutputHandler {
	return &PromptOutputHandler{service: service}
}

// PromptOutput Handlers
func (h *PromptOutputHandler) CreateOutput(c *gin.Context) {
	var output models.PromptOutput
	if err := c.ShouldBindJSON(&output); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.service.Create(&output); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, output)
}

func (h *PromptOutputHandler) GetOutputByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	output, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, output)
}

func (h *PromptOutputHandler) GetAllOutputs(c *gin.Context) {
	outputs, err := h.service.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, outputs)
}

func (h *PromptOutputHandler) UpdateOutput(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var output models.PromptOutput
	if err := c.ShouldBindJSON(&output); err != nil {
		response.BadRequest(c)
		return
	}
	output.ID = uint(id)
	if err := h.service.Update(&output); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, output)
}

func (h *PromptOutputHandler) DeleteOutput(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}
