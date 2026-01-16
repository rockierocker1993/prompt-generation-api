package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type PromptConstraintHandler struct {
	service services.PromptConstraintService
}

func NewPromptConstraintHandler(service services.PromptConstraintService) *PromptConstraintHandler {
	return &PromptConstraintHandler{service: service}
}

// PromptConstraint Handlers
func (h *PromptConstraintHandler) CreateConstraint(c *gin.Context) {
	var constraint models.PromptConstraint
	if err := c.ShouldBindJSON(&constraint); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.service.Create(&constraint); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, constraint)
}

func (h *PromptConstraintHandler) GetConstraintByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	constraint, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, constraint)
}

func (h *PromptConstraintHandler) GetAllConstraints(c *gin.Context) {
	constraints, err := h.service.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, constraints)
}

func (h *PromptConstraintHandler) UpdateConstraint(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var constraint models.PromptConstraint
	if err := c.ShouldBindJSON(&constraint); err != nil {
		response.BadRequest(c)
		return
	}
	constraint.ID = uint(id)
	if err := h.service.Update(&constraint); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, constraint)
}

func (h *PromptConstraintHandler) DeleteConstraint(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}
