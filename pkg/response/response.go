package response

import (
	"net/http"

	"prompt-generation-api/pkg/constants"

	"github.com/gin-gonic/gin"
)

// Success sends a success response
func Success(c *gin.Context, data interface{}) {
	msg := constants.ResponseMessages[constants.RC000]
	c.JSON(http.StatusOK, BaseResponse{
		Data:         data,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC000,
		Status:       true,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// Created sends a created response
func Created(c *gin.Context, data interface{}) {
	msg := constants.ResponseMessages[constants.RC001]
	c.JSON(http.StatusCreated, BaseResponse{
		Data:         data,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC001,
		Status:       true,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// Updated sends an updated response
func Updated(c *gin.Context, data interface{}) {
	msg := constants.ResponseMessages[constants.RC002]
	c.JSON(http.StatusOK, BaseResponse{
		Data:         data,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC002,
		Status:       true,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// Deleted sends a deleted response
func Deleted(c *gin.Context) {
	msg := constants.ResponseMessages[constants.RC003]
	c.JSON(http.StatusOK, BaseResponse{
		Data:         nil,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC003,
		Status:       true,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// BadRequest sends a bad request error response
func BadRequest(c *gin.Context, customMessage ...string) {
	msg := constants.ResponseMessages[constants.RC400]
	if len(customMessage) > 0 {
		msg.MessageEN = customMessage[0]
		if len(customMessage) > 1 {
			msg.MessageID = customMessage[1]
		}
	}
	c.JSON(http.StatusBadRequest, BaseResponse{
		Data:         nil,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC400,
		Status:       false,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// Unauthorized sends an unauthorized error response
func Unauthorized(c *gin.Context) {
	msg := constants.ResponseMessages[constants.RC401]
	c.JSON(http.StatusUnauthorized, BaseResponse{
		Data:         nil,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC401,
		Status:       false,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// Forbidden sends a forbidden error response
func Forbidden(c *gin.Context) {
	msg := constants.ResponseMessages[constants.RC403]
	c.JSON(http.StatusForbidden, BaseResponse{
		Data:         nil,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC403,
		Status:       false,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// NotFound sends a not found error response
func NotFound(c *gin.Context, customMessage ...string) {
	msg := constants.ResponseMessages[constants.RC404]
	if len(customMessage) > 0 {
		msg.MessageEN = customMessage[0]
		if len(customMessage) > 1 {
			msg.MessageID = customMessage[1]
		}
	}
	c.JSON(http.StatusNotFound, BaseResponse{
		Data:         nil,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC404,
		Status:       false,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// Conflict sends a conflict error response
func Conflict(c *gin.Context, customMessage ...string) {
	msg := constants.ResponseMessages[constants.RC409]
	if len(customMessage) > 0 {
		msg.MessageEN = customMessage[0]
		if len(customMessage) > 1 {
			msg.MessageID = customMessage[1]
		}
	}
	c.JSON(http.StatusConflict, BaseResponse{
		Data:         nil,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC409,
		Status:       false,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// UnprocessableEntity sends an unprocessable entity error response
func UnprocessableEntity(c *gin.Context, customMessage ...string) {
	msg := constants.ResponseMessages[constants.RC422]
	if len(customMessage) > 0 {
		msg.MessageEN = customMessage[0]
		if len(customMessage) > 1 {
			msg.MessageID = customMessage[1]
		}
	}
	c.JSON(http.StatusUnprocessableEntity, BaseResponse{
		Data:         nil,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC422,
		Status:       false,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// InternalServerError sends an internal server error response
func InternalServerError(c *gin.Context, customMessage ...string) {
	msg := constants.ResponseMessages[constants.RC500]
	if len(customMessage) > 0 {
		msg.MessageEN = customMessage[0]
		if len(customMessage) > 1 {
			msg.MessageID = customMessage[1]
		}
	}
	c.JSON(http.StatusInternalServerError, BaseResponse{
		Data:         nil,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC500,
		Status:       false,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}

// Paginated sends a paginated response
func Paginated(c *gin.Context, data interface{}, meta PaginationMeta) {
	msg := constants.ResponseMessages[constants.RC000]
	c.JSON(http.StatusOK, PaginatedResponse{
		Data:         data,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: constants.RC000,
		Status:       true,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
		Meta:         meta,
	})
}

// Custom sends a custom response
func Custom(c *gin.Context, httpStatus int, responseCode string, data interface{}, customMessageEN string, customMessageID string) {
	msg, exists := constants.ResponseMessages[responseCode]
	if !exists {
		msg = constants.ResponseMessages[constants.RC500]
	}

	if customMessageEN != "" {
		msg.MessageEN = customMessageEN
	}
	if customMessageID != "" {
		msg.MessageID = customMessageID
	}

	status := httpStatus >= 200 && httpStatus < 300

	c.JSON(httpStatus, BaseResponse{
		Data:         data,
		MessageEN:    msg.MessageEN,
		MessageID:    msg.MessageID,
		ResponseCode: responseCode,
		Status:       status,
		TitleEN:      msg.TitleEN,
		TitleID:      msg.TitleID,
	})
}
