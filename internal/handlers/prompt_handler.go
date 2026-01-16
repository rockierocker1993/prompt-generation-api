package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type PromptHandler struct {
	service services.PromptService
}

func NewPromptHandler(service services.PromptService) *PromptHandler {
	return &PromptHandler{service: service}
}

func (h *PromptHandler) Create(c *gin.Context) {
	var prompt models.Prompt
	if err := c.ShouldBindJSON(&prompt); err != nil {
		response.BadRequest(c, "Invalid request body", "Request tidak valid")
		return
	}

	if err := h.service.Create(&prompt); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal membuat prompt")
		return
	}

	response.Created(c, prompt)
}

func (h *PromptHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ID", "ID tidak valid")
		return
	}

	prompt, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, "Prompt not found", "Prompt tidak ditemukan")
		return
	}

	response.Success(c, prompt)
}

func (h *PromptHandler) GetAll(c *gin.Context) {
	prompts, err := h.service.GetAll()
	if err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengambil data")
		return
	}

	response.Success(c, prompts)
}

func (h *PromptHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ID", "ID tidak valid")
		return
	}

	var prompt models.Prompt
	if err := c.ShouldBindJSON(&prompt); err != nil {
		response.BadRequest(c, "Invalid request body", "Request tidak valid")
		return
	}

	prompt.ID = uint(id)
	if err := h.service.Update(&prompt); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengupdate prompt")
		return
	}

	response.Updated(c, prompt)
}

func (h *PromptHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ID", "ID tidak valid")
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal menghapus prompt")
		return
	}

	response.Deleted(c)
}

func (h *PromptHandler) GetByType(c *gin.Context) {
	promptType := c.Param("type")
	prompts, err := h.service.GetByType(promptType)
	if err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengambil data")
		return
	}

	response.Success(c, prompts)
}

func (h *PromptHandler) GetActive(c *gin.Context) {
	prompts, err := h.service.GetActive()
	if err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengambil data")
		return
	}

	response.Success(c, prompts)
}
