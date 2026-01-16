package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type GeneralSettingHandler struct {
	service services.GeneralSettingService
}

func NewGeneralSettingHandler(service services.GeneralSettingService) *GeneralSettingHandler {
	return &GeneralSettingHandler{service: service}
}

func (h *GeneralSettingHandler) CreateSetting(c *gin.Context) {
	var setting models.GeneralSetting
	if err := c.ShouldBindJSON(&setting); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.service.Create(&setting); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, setting)
}

func (h *GeneralSettingHandler) GetSettingByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	setting, err := h.service.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, setting)
}

func (h *GeneralSettingHandler) GetAllSettings(c *gin.Context) {
	settings, err := h.service.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, settings)
}

func (h *GeneralSettingHandler) UpdateSetting(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var setting models.GeneralSetting
	if err := c.ShouldBindJSON(&setting); err != nil {
		response.BadRequest(c)
		return
	}
	setting.ID = uint(id)
	if err := h.service.Update(&setting); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, setting)
}

func (h *GeneralSettingHandler) DeleteSetting(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.service.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}
