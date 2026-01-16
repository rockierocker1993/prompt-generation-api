package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type PromptTagHandler struct {
	service services.PromptTagService
}

func NewPromptTagHandler(service services.PromptTagService) *PromptTagHandler {
	return &PromptTagHandler{service: service}
}

// PromptTag Handlers
func (h *PromptTagHandler) CreateTag(c *gin.Context) {
	var tag models.PromptTag
	if err := c.ShouldBindJSON(&tag); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.service.Create(&tag); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, tag)
}

func (h *PromptTagHandler) GetTagByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	tag, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, tag)
}

func (h *PromptTagHandler) GetAllTags(c *gin.Context) {
	tags, err := h.service.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, tags)
}

func (h *PromptTagHandler) UpdateTag(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var tag models.PromptTag
	if err := c.ShouldBindJSON(&tag); err != nil {
		response.BadRequest(c)
		return
	}
	tag.ID = uint(id)
	if err := h.service.Update(&tag); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, tag)
}

func (h *PromptTagHandler) DeleteTag(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}
