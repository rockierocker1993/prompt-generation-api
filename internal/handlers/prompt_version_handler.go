package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type PromptVersionHandler struct {
	service services.PromptVersionService
}

func NewPromptVersionHandler(service services.PromptVersionService) *PromptVersionHandler {
	return &PromptVersionHandler{service: service}
}

func (h *PromptVersionHandler) Create(c *gin.Context) {
	var version models.PromptVersion
	if err := c.ShouldBindJSON(&version); err != nil {
		response.BadRequest(c, "Invalid request body", "Request tidak valid")
		return
	}

	if err := h.service.Create(&version); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal membuat versi")
		return
	}

	response.Created(c, version)
}

func (h *PromptVersionHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ID", "ID tidak valid")
		return
	}

	version, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, "Version not found", "Versi tidak ditemukan")
		return
	}

	response.Success(c, version)
}

func (h *PromptVersionHandler) GetAll(c *gin.Context) {
	versions, err := h.service.GetAll()
	if err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengambil data")
		return
	}

	response.Success(c, versions)
}

func (h *PromptVersionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ID", "ID tidak valid")
		return
	}

	var version models.PromptVersion
	if err := c.ShouldBindJSON(&version); err != nil {
		response.BadRequest(c, "Invalid request body", "Request tidak valid")
		return
	}

	version.ID = uint(id)
	if err := h.service.Update(&version); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengupdate versi")
		return
	}

	response.Updated(c, version)
}

func (h *PromptVersionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ID", "ID tidak valid")
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal menghapus versi")
		return
	}

	response.Deleted(c)
}

func (h *PromptVersionHandler) GetByPromptID(c *gin.Context) {
	promptID, err := strconv.ParseUint(c.Param("promptId"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid prompt ID", "Prompt ID tidak valid")
		return
	}

	versions, err := h.service.GetByPromptID(uint(promptID))
	if err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengambil data")
		return
	}

	response.Success(c, versions)
}

func (h *PromptVersionHandler) SetActive(c *gin.Context) {
	promptID, err := strconv.ParseUint(c.Param("promptId"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid prompt ID", "Prompt ID tidak valid")
		return
	}

	versionID, err := strconv.ParseUint(c.Param("versionId"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid version ID", "Version ID tidak valid")
		return
	}

	if err := h.service.SetActive(uint(promptID), uint(versionID)); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal set active version")
		return
	}

	response.Success(c, gin.H{"message": "Version set as active"})
}
