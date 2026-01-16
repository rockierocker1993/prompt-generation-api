package handlers

import (
	"strconv"

	"prompt-generation-api/internal/models"
	"prompt-generation-api/internal/services"
	"prompt-generation-api/pkg/response"

	"github.com/gin-gonic/gin"
)

// Generic CRUD handlers
type CRUDHandler struct {
	TagService        services.PromptTagService
	ConstraintService services.PromptConstraintService
	SettingService    services.GeneralSettingService
	OutputService     services.PromptOutputService
	EvaluationService services.PromptEvaluationService
}

func NewCRUDHandler(
	tagService services.PromptTagService,
	constraintService services.PromptConstraintService,
	settingService services.GeneralSettingService,
	outputService services.PromptOutputService,
	evaluationService services.PromptEvaluationService,
) *CRUDHandler {
	return &CRUDHandler{
		TagService:        tagService,
		ConstraintService: constraintService,
		SettingService:    settingService,
		OutputService:     outputService,
		EvaluationService: evaluationService,
	}
}

// PromptTag Handlers
func (h *CRUDHandler) CreateTag(c *gin.Context) {
	var tag models.PromptTag
	if err := c.ShouldBindJSON(&tag); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.TagService.Create(&tag); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, tag)
}

func (h *CRUDHandler) GetTagByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	tag, err := h.TagService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, tag)
}

func (h *CRUDHandler) GetAllTags(c *gin.Context) {
	tags, err := h.TagService.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, tags)
}

func (h *CRUDHandler) UpdateTag(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var tag models.PromptTag
	if err := c.ShouldBindJSON(&tag); err != nil {
		response.BadRequest(c)
		return
	}
	tag.ID = uint(id)
	if err := h.TagService.Update(&tag); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, tag)
}

func (h *CRUDHandler) DeleteTag(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.TagService.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}

// PromptConstraint Handlers
func (h *CRUDHandler) CreateConstraint(c *gin.Context) {
	var constraint models.PromptConstraint
	if err := c.ShouldBindJSON(&constraint); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.ConstraintService.Create(&constraint); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, constraint)
}

func (h *CRUDHandler) GetConstraintByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	constraint, err := h.ConstraintService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, constraint)
}

func (h *CRUDHandler) GetAllConstraints(c *gin.Context) {
	constraints, err := h.ConstraintService.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, constraints)
}

func (h *CRUDHandler) UpdateConstraint(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var constraint models.PromptConstraint
	if err := c.ShouldBindJSON(&constraint); err != nil {
		response.BadRequest(c)
		return
	}
	constraint.ID = uint(id)
	if err := h.ConstraintService.Update(&constraint); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, constraint)
}

func (h *CRUDHandler) DeleteConstraint(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.ConstraintService.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}

// GeneralSetting Handlers
func (h *CRUDHandler) CreateSetting(c *gin.Context) {
	var setting models.GeneralSetting
	if err := c.ShouldBindJSON(&setting); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.SettingService.Create(&setting); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, setting)
}

func (h *CRUDHandler) GetSettingByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	setting, err := h.SettingService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, setting)
}

func (h *CRUDHandler) GetAllSettings(c *gin.Context) {
	settings, err := h.SettingService.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, settings)
}

func (h *CRUDHandler) UpdateSetting(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var setting models.GeneralSetting
	if err := c.ShouldBindJSON(&setting); err != nil {
		response.BadRequest(c)
		return
	}
	setting.ID = uint(id)
	if err := h.SettingService.Update(&setting); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, setting)
}

func (h *CRUDHandler) DeleteSetting(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.SettingService.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}

// PromptOutput Handlers
func (h *CRUDHandler) CreateOutput(c *gin.Context) {
	var output models.PromptOutput
	if err := c.ShouldBindJSON(&output); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.OutputService.Create(&output); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, output)
}

func (h *CRUDHandler) GetOutputByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	output, err := h.OutputService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, output)
}

func (h *CRUDHandler) GetAllOutputs(c *gin.Context) {
	outputs, err := h.OutputService.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, outputs)
}

func (h *CRUDHandler) UpdateOutput(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var output models.PromptOutput
	if err := c.ShouldBindJSON(&output); err != nil {
		response.BadRequest(c)
		return
	}
	output.ID = uint(id)
	if err := h.OutputService.Update(&output); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, output)
}

func (h *CRUDHandler) DeleteOutput(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.OutputService.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}

// PromptEvaluation Handlers
func (h *CRUDHandler) CreateEvaluation(c *gin.Context) {
	var evaluation models.PromptEvaluation
	if err := c.ShouldBindJSON(&evaluation); err != nil {
		response.BadRequest(c)
		return
	}
	if err := h.EvaluationService.Create(&evaluation); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Created(c, evaluation)
}

func (h *CRUDHandler) GetEvaluationByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	evaluation, err := h.EvaluationService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c)
		return
	}
	response.Success(c, evaluation)
}

func (h *CRUDHandler) GetAllEvaluations(c *gin.Context) {
	evaluations, err := h.EvaluationService.GetAll()
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, evaluations)
}

func (h *CRUDHandler) UpdateEvaluation(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var evaluation models.PromptEvaluation
	if err := c.ShouldBindJSON(&evaluation); err != nil {
		response.BadRequest(c)
		return
	}
	evaluation.ID = uint(id)
	if err := h.EvaluationService.Update(&evaluation); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Updated(c, evaluation)
}

func (h *CRUDHandler) DeleteEvaluation(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.EvaluationService.Delete(uint(id)); err != nil {
		response.InternalServerError(c)
		return
	}
	response.Deleted(c)
}

func (h *CRUDHandler) GetEvaluationScores(c *gin.Context) {
	outputID, _ := strconv.ParseUint(c.Param("outputId"), 10, 32)
	scores, err := h.EvaluationService.GetAverageScores(uint(outputID))
	if err != nil {
		response.InternalServerError(c)
		return
	}
	response.Success(c, scores)
}
