package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type PromptBlockHandler struct {
	service services.PromptBlockService
}

func NewPromptBlockHandler(service services.PromptBlockService) *PromptBlockHandler {
	return &PromptBlockHandler{service: service}
}

func (h *PromptBlockHandler) Create(c *gin.Context) {
	var block models.PromptBlock
	if err := c.ShouldBindJSON(&block); err != nil {
		response.BadRequest(c, "Invalid request body", "Request tidak valid")
		return
	}

	if err := h.service.Create(&block); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal membuat block")
		return
	}

	response.Created(c, block)
}

func (h *PromptBlockHandler) GetByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	block, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, "Block not found", "Block tidak ditemukan")
		return
	}
	response.Success(c, block)
}

func (h *PromptBlockHandler) GetAll(c *gin.Context) {
	blocks, err := h.service.GetAll()
	if err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengambil data")
		return
	}
	response.Success(c, blocks)
}

func (h *PromptBlockHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var block models.PromptBlock
	if err := c.ShouldBindJSON(&block); err != nil {
		response.BadRequest(c, "Invalid request body", "Request tidak valid")
		return
	}
	block.ID = uint(id)
	if err := h.service.Update(&block); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengupdate block")
		return
	}
	response.Updated(c, block)
}

func (h *PromptBlockHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.Delete(uint(id)); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal menghapus block")
		return
	}
	response.Deleted(c)
}

func (h *PromptBlockHandler) GetByVersionID(c *gin.Context) {
	versionID, _ := strconv.ParseUint(c.Param("versionId"), 10, 32)
	blocks, err := h.service.GetByVersionID(uint(versionID))
	if err != nil {
		response.InternalServerError(c, err.Error(), "Gagal mengambil data")
		return
	}
	response.Success(c, blocks)
}

func (h *PromptBlockHandler) Reorder(c *gin.Context) {
	versionID, _ := strconv.ParseUint(c.Param("versionId"), 10, 32)
	var req struct {
		BlockIDs []uint `json:"block_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", "Request tidak valid")
		return
	}
	if err := h.service.Reorder(uint(versionID), req.BlockIDs); err != nil {
		response.InternalServerError(c, err.Error(), "Gagal reorder blocks")
		return
	}
	response.Success(c, gin.H{"message": "Blocks reordered successfully"})
}
